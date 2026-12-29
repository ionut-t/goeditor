package core

import (
	"errors"
	"strings"
)

// deleteRange deletes text from start (inclusive) to end (exclusive).
// Handles multi-line deletions.
func deleteRange(buffer Buffer, start, end Position) *EditorError {
	// Ensure start is before end
	if start.Row > end.Row || (start.Row == end.Row && start.Col > end.Col) {
		start, end = end, start
	}

	if start.Row == end.Row {
		// Single line deletion
		count := end.Col - start.Col
		if count > 0 {
			return buffer.DeleteRunesAt(start.Row, start.Col, count)
		}
		return nil
	}

	// Multi-line deletion
	// 1. Delete from start.Col to end of start line
	startLineLen := buffer.LineRuneCount(start.Row)
	if startLineLen > start.Col {
		if err := buffer.DeleteRunesAt(start.Row, start.Col, startLineLen-start.Col); err != nil {
			return err
		}
	}

	// 2. Delete full lines between start.Row and end.Row
	// We delete from bottom-up to keep indices stable
	for r := end.Row - 1; r > start.Row; r-- {
		lineLen := buffer.LineRuneCount(r)
		// Delete line + newline
		if err := buffer.DeleteRunesAt(r, 0, lineLen+1); err != nil {
			return err
		}
	}

	// 3. Delete from start of end line to end.Col, then merge with start line
	// The end line is now at start.Row + 1
	if err := buffer.DeleteRunesAt(start.Row+1, 0, end.Col); err != nil {
		return err
	}

	// Merge start.Row and the remains of end line (which is now at start.Row+1)
	// Deleting the newline at the end of start.Row merges them.
	return buffer.DeleteRunesAt(start.Row, buffer.LineRuneCount(start.Row), 1)
}

// deleteLineRange deletes an inclusive range of lines [startRow, endRow].
// It handles single-line buffers correctly and returns content in top-to-bottom order.
func deleteLineRange(editor Editor, buffer Buffer, startRow, endRow int) (string, *EditorError) {
	if startRow < 0 || endRow >= buffer.LineCount() || startRow > endRow {
		return "", &EditorError{
			id:  ErrInvalidPositionId,
			err: errors.New("invalid line range for deletion"),
		}
	}

	// Collect content in top-to-bottom order before deleting
	var deletedContent strings.Builder

	// Delete lines from bottom up to keep indices valid, collecting content top-to-bottom
	lineContents := make([]string, endRow-startRow+1)
	for i := startRow; i <= endRow; i++ {
		lineContents[i-startRow] = string(buffer.GetLineRunes(i)) + "\n"
	}
	for i := range lineContents {
		deletedContent.WriteString(lineContents[i])
	}

	var firstErr *EditorError

	for i := endRow; i >= startRow; i-- {
		lineRunes := buffer.GetLineRunes(i)

		var err *EditorError
		if buffer.LineCount() == 1 {
			// Only line left — clear it but keep the row
			err = buffer.DeleteRunesAt(i, 0, len(lineRunes))
		} else if i == buffer.LineCount()-1 {
			// Last line in a multi-line buffer: clear content then remove the row
			// by deleting the newline at the end of the previous line.
			if len(lineRunes) > 0 {
				err = buffer.DeleteRunesAt(i, 0, len(lineRunes))
			}
			if err == nil {
				err = buffer.DeleteRunesAt(i-1, buffer.LineRuneCount(i-1), 1)
			}
		} else {
			err = buffer.DeleteRunesAt(i, 0, len(lineRunes)+1)
		}

		if err != nil && firstErr == nil {
			firstErr = err
		}
	}

	// Adjust cursor after deletion
	cursor := buffer.GetCursor()
	newRow := startRow
	if newRow >= buffer.LineCount() {
		newRow = max(buffer.LineCount()-1, 0)
	}
	cursor.Position.Row = newRow
	buffer.SetCursor(cursor)
	cursor = buffer.GetCursor()
	cursor.MoveToFirstNonBlank(buffer)
	buffer.SetCursor(cursor)

	return deletedContent.String(), firstErr
}

// lineChangeStart returns where a linewise operator from pos to the first
// non-blank of row (where dd, cc, S, gg and G go) starts its change, for
// undo: the earlier of the two.
func lineChangeStart(buffer Buffer, pos Position, row int) Position {
	start, _ := NormalizeSelection(pos, Position{Row: row, Col: firstNonBlankCol(buffer.GetLineRunes(row))})
	return start
}

// linesChangeStart is lineChangeStart for dd, cc and S over count lines from
// pos.
func linesChangeStart(buffer Buffer, pos Position, count int) Position {
	return lineChangeStart(buffer, pos, min(pos.Row+count-1, buffer.LineCount()-1))
}

// cutLines is deleteLineRange for a linewise delete (dd, dj, dG, Vd): the
// deleted lines go in the registers, unless the delete failed.
func cutLines(editor Editor, buffer Buffer, startRow, endRow int) (string, *EditorError) {
	content, err := deleteLineRange(editor, buffer, startRow, endRow)
	if err == nil {
		deleteText(editor, register{text: content, typ: registerLinewise})
	}

	return content, err
}

// deleteLines deletes `count` lines starting from the cursor row, storing
// them as cutLines does.
func deleteLines(editor Editor, buffer Buffer, count int) (string, *EditorError) {
	cursor := buffer.GetCursor()
	startRow := cursor.Position.Row
	endRow := startRow + count - 1
	if endRow >= buffer.LineCount() {
		endRow = buffer.LineCount() - 1
	}

	return cutLines(editor, buffer, startRow, endRow)
}

// joinLines implements 'J' and, with spaces off, 'gJ': join the current line
// with the line(s) below. J replaces the newline and the next line's leading
// whitespace with a single space; gJ only removes the newline. A count of 1
// or 2 joins two lines; larger counts join count lines.
func joinLines(editor Editor, buffer Buffer, count int, spaces bool) *EditorError {
	cursor := buffer.GetCursor()
	row := cursor.Position.Row
	joins := max(count-1, 1)
	joined := false

	for range joins {
		if row >= buffer.LineCount()-1 {
			break
		}
		lineLen := buffer.LineRuneCount(row)
		nextRunes := buffer.GetLineRunes(row + 1)

		lead := 0
		for spaces && lead < len(nextRunes) && isWhiteSpace(nextRunes[lead]) {
			lead++
		}

		// Remove the newline, then the joined line's leading whitespace.
		if err := buffer.DeleteRunesAt(row, lineLen, 1); err != nil {
			return err
		}
		if lead > 0 {
			if err := buffer.DeleteRunesAt(row, lineLen, lead); err != nil {
				return err
			}
		}

		// Insert a single space unless the first half is empty or already ends
		// in whitespace, the joined part is empty, or it starts with ')'.
		merged := buffer.GetLineRunes(row)
		needSpace := spaces && lineLen > 0 && lineLen < len(merged) &&
			!isWhiteSpace(merged[lineLen-1]) && merged[lineLen] != ')'
		if needSpace {
			if err := buffer.InsertRunesAt(row, lineLen, []rune{' '}); err != nil {
				return &EditorError{id: ErrInvalidPositionId, err: err}
			}
		}

		// Cursor lands on the join point (the inserted space, or the first
		// character of the joined part).
		cursor.Position = Position{Row: row, Col: lineLen}
		joined = true
	}

	if joined {
		lineLen := buffer.LineRuneCount(row)
		if cursor.Position.Col >= lineLen && lineLen > 0 {
			cursor.Position.Col = lastCol(buffer, row, false)
		}
		buffer.SetCursor(cursor)
	}

	return nil
}

// joinSelection is J (spaces on) and gJ (spaces off) on a visual selection
// over rows start.Row to endRow: it joins those lines, at least two, as
// [count]J does with the line count. With only the last line selected there
// is nothing to join: as in Vim, the text stays, the cursor goes to start,
// visual mode ends, and the command is still the change '.' repeats. start is
// the selection's start (column 0 linewise), and changeStart where undo puts
// the cursor back.
func joinSelection(editor Editor, buffer Buffer, start Position, endRow int, changeStart Position, spaces bool) *EditorError {
	var err *EditorError
	cursor := buffer.GetCursor()
	cursor.Position = start
	buffer.SetCursor(cursor)
	if start.Row == endRow && endRow == buffer.LineCount()-1 {
		countAsChange(editor)
	} else {
		markChangeStart(editor, changeStart)
		err = joinLines(editor, buffer, endRow-start.Row+1, spaces)
	}
	editor.SetNormalMode()
	endVisualOperator(buffer)
	return err
}

// deleteVisualSelection deletes the text covered by a charwise visual selection.
// Returns the deleted content, the cursor position after deletion, and any error.
func deleteVisualSelection(editor Editor, buffer Buffer, startPos, endPos Position) (string, Position, *EditorError) {
	var err *EditorError

	var deletedContent string
	startSel, endSel := NormalizeSelection(startPos, endPos)
	endSel = lastRuneOf(buffer, endSel) // the end takes its composing characters
	markChangeStart(editor, startSel)
	finalCursorPos := startSel // Default final position is the start of selection

	// Simple case: Single line selection
	if startSel.Row == endSel.Row {
		lineRunes := buffer.GetLineRunes(startSel.Row)
		count := endSel.Col - startSel.Col + 1 // Inclusive delete
		if count > 0 {
			endCol := min(startSel.Col+count, len(lineRunes))
			deletedContent = string(lineRunes[startSel.Col:endCol])
			err = buffer.DeleteRunesAt(startSel.Row, startSel.Col, count)
		}
	} else {
		// Multi-line selection.
		// First, gather all the content that will be deleted.
		var contentBuilder strings.Builder
		// Part of the first line
		startLineRunes := buffer.GetLineRunes(startSel.Row)
		if startSel.Col < len(startLineRunes) {
			contentBuilder.WriteString(string(startLineRunes[startSel.Col:]))
		}
		contentBuilder.WriteString("\n")

		// Intermediate lines
		for i := startSel.Row + 1; i < endSel.Row; i++ {
			lineRunes := buffer.GetLineRunes(i)
			contentBuilder.WriteString(string(lineRunes))
			contentBuilder.WriteString("\n")
		}

		// Part of the last line
		endLineRunes := buffer.GetLineRunes(endSel.Row)
		if endSel.Col+1 <= len(endLineRunes) {
			contentBuilder.WriteString(string(endLineRunes[:endSel.Col+1]))
		} else {
			contentBuilder.WriteString(string(endLineRunes))
		}
		deletedContent = contentBuilder.String()

		// 1. Delete from startCol to end of startLine
		startLine := buffer.GetLineRunes(startSel.Row)
		startLineLen := len(startLine)
		delCount1 := startLineLen - startSel.Col
		if delCount1 > 0 {
			if err := buffer.DeleteRunesAt(startSel.Row, startSel.Col, delCount1); err != nil {
				return "", finalCursorPos, err
			}
		}

		// 2. Delete intermediate full lines
		linesToDelete := endSel.Row - startSel.Row - 1
		for range linesToDelete {
			targetRow := startSel.Row + 1
			lineLen := buffer.LineRuneCount(targetRow)
			err = buffer.DeleteRunesAt(targetRow, 0, lineLen+1)
			if err != nil {
				return "", finalCursorPos, err
			}
		}

		// 3. Delete from beginning of the original endLine up to endCol
		currentEndRow := startSel.Row + 1
		if currentEndRow < buffer.LineCount() {
			delCount2 := endSel.Col + 1
			if delCount2 > 0 {
				err = buffer.DeleteRunesAt(currentEndRow, 0, delCount2)
				if err != nil {
					return "", finalCursorPos, err
				}
			}

			// 4. Merge lines
			startLineLenAfterDel := buffer.LineRuneCount(startSel.Row)
			if startLineLenAfterDel >= 0 && startSel.Row+1 < buffer.LineCount() {
				err = buffer.DeleteRunesAt(startSel.Row, startLineLenAfterDel, 1)
				if err != nil {
					return "", finalCursorPos, err
				}
			}
		} else {
			if startLineLen == delCount1 && buffer.LineRuneCount(startSel.Row) == 0 && startSel.Row+1 < buffer.LineCount() {
				err = buffer.DeleteRunesAt(startSel.Row, 0, 1)
				if err != nil {
					return "", finalCursorPos, err
				}
			}
		}
	}

	return deletedContent, finalCursorPos, err
}
