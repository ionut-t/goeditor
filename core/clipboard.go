package core

import (
	"errors"
	"fmt"
	"slices"
)

// readClipboard returns the clipboard's content, or an error if there is no
// clipboard or it can't be read.
func (e *editor) readClipboard() (string, error) {
	if e.clipboard == nil {
		return "", errors.New("clipboard handler not set")
	}
	content, err := e.clipboard.Read()
	if err != nil {
		return "", fmt.Errorf("failed to read clipboard: %w", err)
	}
	return content, nil
}

// paster is implemented by the editor so that p and P can take a count, and
// visual p can paste text as lines or split a line for them, without it being
// part of the public Editor interface.
type paster interface {
	paste(before bool, count int) (string, *EditorError)
	pasteLines(before bool, count int) (string, *EditorError)
	pasteSplit(count int) (string, *EditorError)
	putTooLong(count int, lines bool) *EditorError
}

func (e *editor) PasteAfter() (string, error) {
	content, err := e.paste(false, 1)
	if err != nil {
		return "", err.err
	}
	return content, nil
}

func (e *editor) PasteBefore() (string, error) {
	content, err := e.paste(true, 1)
	if err != nil {
		return "", err.err
	}
	return content, nil
}

// paste puts count copies of the clipboard after the cursor, or before it,
// with one edit, and returns the clipboard's content. Content ending in a
// newline is linewise (all line-wise yanks, yy and Vy, append one): it goes
// below the cursor line, or above it, whatever the column. Otherwise it goes
// after the cursor char, or at the cursor. The cursor goes where Vim's p puts
// it: the first non-blank of the first pasted line for a linewise paste, the
// last pasted char for text within a line, and the first pasted char for text
// spanning lines. A count over maxRepeatedInsert runes in all fails with
// ErrTextTooLong and pastes nothing; a single copy has no limit, as a single
// insert has none.
func (e *editor) paste(before bool, count int) (string, *EditorError) {
	content, err := e.readClipboard()
	if err != nil {
		return "", &EditorError{id: ErrFailedToPasteId, err: err}
	}
	return content, e.put([]rune(content), placeFor(before), count)
}

// putPlace is where put puts linewise text: below the cursor line, above it,
// or between the halves of the cursor line split at the cursor.
type putPlace int

const (
	putAfter putPlace = iota
	putBefore
	putSplit
)

func placeFor(before bool) putPlace {
	if before {
		return putBefore
	}
	return putAfter
}

// pasteLines is paste for p and P over a linewise selection: text within a
// line, or spanning lines, goes in as whole lines of its own, as Vim puts a
// charwise register with PUT_LINE. Linewise content is pasted as it is.
func (e *editor) pasteLines(before bool, count int) (string, *EditorError) {
	content, err := e.readClipboard()
	if err != nil {
		return "", &EditorError{id: ErrFailedToPasteId, err: err}
	}
	return content, e.put(asLines([]rune(content)), placeFor(before), count)
}

// asLines returns text as pasteLines puts it: ending in a line break, which
// text within a line or spanning lines doesn't have. Linewise text is
// returned as it is.
func asLines(text []rune) []rune {
	if len(text) > 0 && text[len(text)-1] != '\n' {
		text = append(text, '\n')
	}
	return text
}

// pasteSplit is paste for p and P over a charwise selection, with the cursor
// where the deleted selection began, which can be past the end of the line.
// Linewise content splits the line there and goes in between the halves, as
// Vim puts it with PUT_LINE_SPLIT; other text goes in at the cursor.
func (e *editor) pasteSplit(count int) (string, *EditorError) {
	content, err := e.readClipboard()
	if err != nil {
		return "", &EditorError{id: ErrFailedToPasteId, err: err}
	}
	return content, e.put([]rune(content), putSplit, count)
}

// put inserts count copies of text as paste describes, linewise text at
// place. Other text goes after the cursor char with putAfter, and at the
// cursor otherwise.
func (e *editor) put(text []rune, place putPlace, count int) *EditorError {
	if len(text) == 0 {
		return nil
	}
	count = max(count, 1)
	if err := repeatLimit(len(text), count); err != nil {
		return err
	}
	all := slices.Repeat(text, count)

	cursor := e.buffer.GetCursor()
	row := cursor.Position.Row
	lineLen := e.buffer.LineRuneCount(row)

	if all[len(all)-1] == '\n' {
		at := 0
		switch place {
		case putAfter:
			// The line break moves from the end of the pasted lines to
			// before them, so they start on the next line. Shifted in
			// place: a long paste isn't copied a second time.
			copy(all[1:], all)
			all[0] = '\n'
			at = lineLen
		case putSplit:
			// A line break before the lines as well: the rest of the line
			// after the cursor goes on a line of its own below them.
			all = slices.Insert(all, 0, '\n')
			at = min(cursor.Position.Col, lineLen)
		}
		// Before: inserting the lines at (row, 0) pushes the current line
		// down, so the first pasted line is at row.
		if err := e.buffer.InsertRunesAt(row, at, all); err != nil {
			return &EditorError{id: ErrInvalidPositionId, err: err}
		}
		if place != putBefore {
			cursor.Position.Row++
		}
		cursor.MoveToFirstNonBlank(e.buffer)
		e.buffer.SetCursor(cursor)
		return nil
	}

	col := cursor.Position.Col
	if place == putAfter {
		// After the cursor char and its composing characters; on an empty
		// line that would be past the end, so the text goes at col 0.
		col = min(charEnd(e.buffer.GetLineRunes(row), col), lineLen)
	}
	if err := e.buffer.InsertRunesAt(row, col, all); err != nil {
		return &EditorError{id: ErrInvalidPositionId, err: err}
	}
	cursor.Position.Col = col
	if !slices.Contains(text, '\n') {
		// On the last pasted character, not on a composing character of it.
		cursor.Position.Col = charStart(e.buffer.GetLineRunes(row), col+len(all)-1)
	}
	cursor.Preferred = cursor.Position.Col
	e.buffer.SetCursor(cursor)
	return nil
}

// repeatLimit returns ErrTextTooLong when count copies of size runes are more
// than maxRepeatedInsert runes.
func repeatLimit(size, count int) *EditorError {
	if count > 1 && size > maxRepeatedInsert/count {
		return textTooLong(count, size, "rune")
	}
	return nil
}

// putTooLong returns the error put would return for count copies of the
// clipboard, as pasteLines puts them when lines is set and as pasteSplit
// does otherwise, so visual p and P can fail before deleting the selection.
// A clipboard that can't be read is left for the paste to report.
func (e *editor) putTooLong(count int, lines bool) *EditorError {
	if count <= 1 {
		return nil
	}
	content, err := e.readClipboard()
	if err != nil {
		return nil
	}
	text := []rune(content)
	if lines {
		text = asLines(text)
	}
	return repeatLimit(len(text), count)
}

// checkPutCount returns the paster's putTooLong error for an Editor that has
// one; any other pastes one copy, which has no limit.
func checkPutCount(editor Editor, count int, lines bool) *EditorError {
	if p, ok := editor.(paster); ok {
		return p.putTooLong(count, lines)
	}
	return nil
}

// yankNothing empties the clipboard, as Vim's yank over an empty range
// (y0 in column 0) empties the register.
func (e *editor) yankNothing() error {
	return e.storeText(register{}, false)
}
