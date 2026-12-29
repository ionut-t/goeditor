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

// unnamedTarget is the register the unnamed register "" points to: the one
// written last.
type unnamedTarget int

const (
	unnamedNone     unnamedTarget = iota // nothing yanked or deleted yet
	unnamedYank                          // "0
	unnamedNumbered                      // "1
	unnamedSmall                         // "-
)

// registers holds the registers Vim's yank and delete rules fill: "0, "1 to
// "9, "- and the "" pointer to the one written last. Nothing reads "2 to "9
// yet; they are kept so a later "x prefix only needs a key parser.
type registers struct {
	yank     register    // "0: the last yank
	numbered [9]register // "1 to "9: deletes of whole lines or over lines
	small    register    // "-: the last delete within one line
	unnamed  unnamedTarget

	// useRegOne makes the delete in progress write "1 whatever its size, as
	// Vim does after the motions % ( ) ` / ? n N { } (op_delete's
	// use_reg_one), set around the operator (useRegisterOne).
	useRegOne bool

	// written is the core's last clipboard write, so text read back
	// unchanged keeps its type: v$y stays charwise with a string clipboard.
	written register
}

// get returns the register "" points to, and false if nothing was yanked or
// deleted yet.
func (r *registers) get() (register, bool) {
	switch r.unnamed {
	case unnamedYank:
		return r.yank, true
	case unnamedNumbered:
		return r.numbered[0], true
	case unnamedSmall:
		return r.small, true
	}
	return register{}, false
}

// errNothingInRegister is ErrNothingInRegister for the unnamed register.
var errNothingInRegister = fmt.Errorf("%w \"", ErrNothingInRegister)

// storeYanked applies Vim's op_yank rules to r: it goes in "0, "" points to
// it, and with a clipboard set it is written there too. A yank of text (not
// of an empty range) dispatches a YankSignal once it is stored. A failed
// clipboard write is returned; "0 has r anyway.
func (e *editor) storeYanked(r register) error {
	e.registers.yank = r
	e.registers.unnamed = unnamedYank
	if err := e.writeClipboard(r); err != nil {
		return err
	}
	if r.text != "" {
		e.DispatchSignal(YankSignal{content: r.text})
	}
	return nil
}

// storeDeleted applies Vim's op_delete rules to r, the text a delete or a
// change removed:
//   - linewise text, text over lines, or any delete after a motion that
//     sets useRegOne: "1 to "8 move down to "2 to "9 and r goes in "1;
//   - text within one line that isn't linewise (with useRegOne too): r goes
//     in "-;
//
// and "" points to the last one written. "0 keeps the last yank. With a
// clipboard set r is written there too. A failed write doesn't stop the
// delete, so it is sent as an ErrorSignal (ErrFailedToYank), as f and t
// send a missing character, and the command goes on: a mapping or a .
// replay stops at a returned error.
func (e *editor) storeDeleted(r register) {
	if r.text == "" {
		return // v d on an empty buffer deletes nothing, and Vim keeps the registers
	}
	regs := &e.registers
	withinLine := r.typ == registerCharwise && !strings.Contains(r.text, "\n")
	if !withinLine || regs.useRegOne {
		copy(regs.numbered[1:], regs.numbered[:len(regs.numbered)-1])
		regs.numbered[0] = r
		regs.unnamed = unnamedNumbered
	}
	if withinLine {
		regs.small = r
		regs.unnamed = unnamedSmall
	}
	if err := e.writeClipboard(r); err != nil {
		e.DispatchError(ErrFailedToYankId, err)
	}
}

// writeClipboard writes r to the clipboard, if there is one, and remembers
// it for readRegister. A failed write keeps the last one remembered: the
// clipboard most likely still holds it, and readRegister checks the text.
func (e *editor) writeClipboard(r register) error {
	if e.clipboard == nil {
		return nil
	}

	if err := e.clipboard.Write(r.text); err != nil {
		return fmt.Errorf("failed to copy to clipboard: %w", err)
	}

	e.registers.written = r
	return nil
}

// readRegister returns what p and P put: the clipboard's text with a
// clipboard set, otherwise the register "" points to. Clipboard text the
// core wrote itself keeps the type it was written with; other text (copied
// in another app) is linewise only if it ends in a line break, Vim's rule for
// the system clipboard. An empty clipboard is an empty register, which puts
// nothing. Without a clipboard, nothing yanked or deleted yet is Vim's E353.
func (e *editor) readRegister() (register, error) {
	if e.clipboard == nil {
		r, ok := e.registers.get()
		if !ok {
			return register{}, errNothingInRegister
		}
		return r, nil
	}
	text, err := e.clipboard.Read()
	if err != nil {
		return register{}, fmt.Errorf("failed to read clipboard: %w", err)
	}
	if text == e.registers.written.text {
		return e.registers.written, nil
	}
	// The clipboard moved on: text copied elsewhere later that happens to
	// match isn't the core's write. A replacement with the same text, with
	// no read in between, can't be told apart from a string clipboard.
	e.registers.written = register{}
	if strings.HasSuffix(text, "\n") {
		return register{text: text, typ: registerLinewise}, nil
	}
	return register{text: text, typ: registerCharwise}, nil
}

// registerStore is implemented by the editor so that commands can store the
// text they yank or delete, without it being part of the public Editor
// interface.
type registerStore interface {
	storeYanked(r register) error
	storeDeleted(r register)
	setUseRegOne(on bool)
}

var errNoRegisterStore = errors.New("editor can't store text")

// yankText stores r as a yank (storeYanked).
func yankText(editor Editor, r register) error {
	s, ok := editor.(registerStore)
	if !ok {
		return errNoRegisterStore
	}
	return s.storeYanked(r)
}

// deleteText stores r as text a delete or a change removed (storeDeleted);
// call it only once the removal has succeeded. An Editor that isn't the
// core one stores nothing.
func deleteText(editor Editor, r register) {
	if s, ok := editor.(registerStore); ok {
		s.storeDeleted(r)
	}
}

func (e *editor) setUseRegOne(on bool) {
	e.registers.useRegOne = on
}

// useRegisterOne makes deletes write "1 until the returned function is
// called, for the motions after which Vim always does (% { }).
func useRegisterOne(editor Editor) func() {
	s, ok := editor.(registerStore)
	if !ok {
		return func() {}
	}

	s.setUseRegOne(true)

	return func() { s.setUseRegOne(false) }
}

// charwise returns text as a charwise register.
func charwise(text string) register {
	return register{text: text, typ: registerCharwise}
}

// linesIn returns the rows [startRow, endRow] as a linewise register.
func linesIn(buffer Buffer, startRow, endRow int) register {
	return textIn(buffer, Position{Row: startRow}, Position{Row: endRow}, registerLinewise)
}

// setYankHighlight sets the range a yank highlights; the zero Range clears it.
func setYankHighlight(editor Editor, r Range) {
	state := editor.GetState()
	state.YankHighlight = r
	editor.SetState(state)
}
