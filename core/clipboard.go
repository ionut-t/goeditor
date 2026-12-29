package core

import "slices"

// paster is implemented by the editor so that p and P can take a count, and
// visual p and P can read the register before they delete the selection,
// without it being part of the public Editor interface.
type paster interface {
	paste(before bool, count int) (string, *EditorError)
	readPut() (register, *EditorError)
	put(r register, place putPlace, count int) *EditorError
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

// paste puts count copies of the unnamed register (the clipboard, when
// there is one) after the cursor, or before it, with one edit, and returns
// its text. Linewise text goes below the cursor line, or above it, whatever
// the column. Otherwise it goes after the cursor char, or at the cursor. The
// cursor goes where Vim's p puts it: the first non-blank of the first pasted
// line for a linewise paste, the last pasted char for text within a line,
// and the first pasted char for text spanning lines. A count over
// maxRepeatedInsert runes in all fails with ErrTextTooLong and pastes
// nothing; a single copy has no limit, as a single insert has none.
func (e *editor) paste(before bool, count int) (string, *EditorError) {
	r, err := e.readPut()
	if err != nil {
		return "", err
	}

	return r.text, e.put(r, placeFor(before), count)
}

// readPut returns the register p and P put (readRegister), or
// ErrFailedToPaste.
func (e *editor) readPut() (register, *EditorError) {
	r, err := e.readRegister()
	if err != nil {
		return register{}, &EditorError{id: ErrFailedToPasteId, err: err}
	}

	return r, nil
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

// asLines returns r as p and P over a linewise selection put it: a charwise
// register goes in as whole lines of its own, as Vim puts it with PUT_LINE,
// so its text gets a line break at the end (a v$y register ending in one
// gives an empty line more). A linewise register is returned as it is.
func asLines(r register) register {
	if r.typ == registerCharwise && r.text != "" {
		r = register{text: r.text + "\n", typ: registerLinewise}
	}

	return r
}

// put inserts count copies of r as paste describes, linewise text at place:
// with putSplit it splits the line at the cursor and goes in between the
// halves, as Vim puts it with PUT_LINE_SPLIT over a charwise selection that
// was deleted (the cursor can be past the end of the line there). Charwise
// text goes after the cursor char with putAfter, and at the cursor
// otherwise.
func (e *editor) put(r register, place putPlace, count int) *EditorError {
	text := []rune(r.text)
	if len(text) == 0 {
		return nil
	}

	linewise := r.typ == registerLinewise
	count = max(count, 1)
	if err := repeatLimit(len(text), count); err != nil {
		return err
	}

	all := slices.Repeat(text, count)

	cursor := e.buffer.GetCursor()
	row := cursor.Position.Row
	lineLen := e.buffer.LineRuneCount(row)

	if linewise {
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

// yankNothing yanks an empty register, as Vim's yank over an empty range
// (y0 in column 0) does.
func (e *editor) yankNothing() error {
	return e.storeYanked(register{})
}
