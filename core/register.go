package core

import (
	"errors"
	"fmt"
	"strings"
)

// registerType says how a register's text is put back: within or across
// lines (charwise), or as whole lines (linewise).
type registerType int

const (
	registerCharwise registerType = iota
	registerLinewise
)

// register is text taken from the buffer together with its type.
type register struct {
	text string
	typ  registerType
}

// textIn returns the text from start to end, both inclusive, in either
// order. Charwise, the end takes its composing characters, and an end on a
// line break (past the line's last character) takes the line break, except
// on the last line, which has none. Linewise, the columns are ignored and the
// text is the whole lines, each ending in a line break. It only reads the
// buffer.
func textIn(buffer Buffer, start, end Position, t registerType) register {
	start, end = NormalizeSelection(start, end)
	var b strings.Builder

	if t == registerLinewise {
		for row := start.Row; row <= end.Row; row++ {
			b.WriteString(string(buffer.GetLineRunes(row)))
			b.WriteByte('\n')
		}
		return register{text: b.String(), typ: registerLinewise}
	}

	end = lastRuneOf(buffer, end)
	for row := start.Row; row <= end.Row; row++ {
		line := buffer.GetLineRunes(row)
		from, to := 0, len(line)
		if row == start.Row {
			from = min(max(start.Col, 0), len(line))
		}
		if row == end.Row {
			to = max(min(end.Col+1, len(line)), from)
		}
		b.WriteString(string(line[from:to]))
		if row < end.Row {
			b.WriteByte('\n')
		}
	}
	if end.Col >= buffer.LineRuneCount(end.Row) && end.Row < buffer.LineCount()-1 {
		b.WriteByte('\n')
	}
	return register{text: b.String(), typ: registerCharwise}
}

// storeText writes r to the clipboard. A yank also dispatches a YankSignal;
// the text visual x and c delete is written without one.
func (e *editor) storeText(r register, yank bool) error {
	if e.clipboard == nil {
		return errors.New("clipboard handler not set")
	}
	if err := e.clipboard.Write(r.text); err != nil {
		return fmt.Errorf("failed to copy to clipboard: %w", err)
	}
	if yank {
		e.DispatchSignal(YankSignal{content: r.text})
	}
	return nil
}

// textStorer is implemented by the editor so that commands can store the
// text they yank or cut, without it being part of the public Editor
// interface.
type textStorer interface {
	storeText(r register, yank bool) error
}

var errNoTextStorer = errors.New("editor can't store text")

// yankText stores r as a yank.
func yankText(editor Editor, r register) error {
	return store(editor, r, true)
}

// cutText stores r as text that is about to be deleted.
func cutText(editor Editor, r register) error {
	return store(editor, r, false)
}

func store(editor Editor, r register, yank bool) error {
	s, ok := editor.(textStorer)
	if !ok {
		return errNoTextStorer
	}
	return s.storeText(r, yank)
}

// setYankHighlight sets the range a yank highlights; the zero Range clears it.
func setYankHighlight(editor Editor, r Range) {
	state := editor.GetState()
	state.YankHighlight = r
	editor.SetState(state)
}
