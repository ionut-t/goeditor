package core

import "errors"

// visualOperations is what handleVisualPrefix needs from a visual mode to run
// the g commands that act on the selection.
type visualOperations interface {
	join(editor Editor, buffer Buffer, spaces bool) *EditorError
	handleAction(editor Editor, buffer Buffer, key KeyEvent, count int) (bool, *EditorError)
}

// handleVisualPrefix runs the key that completes a g or z prefix in any
// visual mode. gJ joins the selection as J does, but without spaces, and
// gu/gU/g~ are u/U/~; both ignore the count.
func handleVisualPrefix(m visualOperations, prefix rune, editor Editor, buffer Buffer, key KeyEvent) *EditorError {
	switch prefix {
	case 'g':
		count := takeCount(editor)
		editor.UpdateCommand("")
		if key.Modifiers&ModCtrl == 0 {
			switch key.Rune {
			case 'J':
				return m.join(editor, buffer, false)
			case 'u', 'U', '~':
				_, err := m.handleAction(editor, buffer, key, count)
				return err
			}
		}
		handleVisualGKey(editor, buffer, key, count)
	case 'z':
		handleZKey(editor, buffer, key, takeCount(editor))
	}
	return nil
}

// handleVisualGKey handles the g commands that move the cursor or leave the
// selection alone (gg / ge / gx). [count]gg goes to line count, as in normal
// mode. count is 0 when none was typed.
func handleVisualGKey(editor Editor, buffer Buffer, key KeyEvent, count int) {
	cursor := buffer.GetCursor()
	switch key.Rune {
	case 'g':
		cursor.moveToLine(buffer, max(count, 1))
		buffer.SetCursor(cursor)
	case 'e':
		moveErr := cursor.MoveWordToEndBackward(buffer, max(count, 1), editor.CharClass)
		if moveErr == nil || errors.Is(moveErr, ErrStartOfBuffer) {
			buffer.SetCursor(cursor)
		}
	case 'x': // gx — open the selected text; the selection stays
		if target := visualSelectionText(editor, buffer); target != "" {
			editor.DispatchSignal(OpenSignal{target: target})
		}
	}
}

// applyVisualMotion handles motion keys shared by all visual modes.
//
// Covers: j/k and Down/Up, Ctrl-D/U, {/}, 0/$ and Home/End, ^, G, w/e/b, Enter,
// ;/,, / and ?, n/N, */#. Any other Ctrl key is ignored.
// Excludes:
//   - h/l, Left/Right, Backspace, Space — handled by each mode before it calls this
//   - g, z            — prefixes, completed by handleVisualPrefix before reaching here
//   - f/F/t/T         — started by each mode before its count is taken, so 3fx keeps the 3
//   - PageUp/PageDown — handled by visual line mode only; they do nothing in visual mode
//
// count is 0 when none was typed; motions treat that as 1.
//
// Returns (movementAttempted, earlyReturn, moveErr).
// earlyReturn=true signals the caller must return nil immediately (search mode entered).
func applyVisualMotion(
	cs *charSearchState,
	editor Editor,
	buffer Buffer,
	cursor *Cursor,
	key KeyEvent,
	count int,
) (movementAttempted bool, earlyReturn bool, moveErr error) {
	scrollCount := count // 0 keeps 'scroll'; an explicit count, even 1, sets it
	lineCount := count   // 0 sends G to the last line; a count sends it to that line
	count = max(count, 1)
	switch {
	// Ctrl-modified keys first: normalisation puts the letter in Rune, so they
	// would otherwise match the plain-letter motions below.
	case key.IsCtrl('d'), key.IsCtrl('u'):
		*cursor, moveErr = editor.ScrollHalfPage(key.IsCtrl('d'), scrollCount)
		movementAttempted = true
	case key.Modifiers&ModCtrl != 0:
		// Unbound Ctrl combination — ignore rather than fall through.
	case key.Rune == 'j' || key.Key == KeyDown:
		moveErr = cursor.moveDown(buffer, count, true)
		movementAttempted = true
	case key.Rune == 'k' || key.Key == KeyUp:
		moveErr = cursor.moveUp(buffer, count, true)
		movementAttempted = true
	case key.Rune == '{':
		moveErr = cursor.MoveBlockBackward(buffer, count)
		movementAttempted = true
	case key.Rune == '}':
		moveErr = cursor.MoveBlockForward(buffer, count)
		movementAttempted = true
	case key.Rune == '0' || key.Key == KeyHome:
		cursor.MoveToLineStart()
		movementAttempted = true
	case key.Rune == '$' || key.Key == KeyEnd: // onto the line break, so it is selected
		moveErr = cursor.moveToLineEnd(buffer, count, true)
		movementAttempted = true
	case key.Rune == '^':
		cursor.MoveToFirstNonBlank(buffer)
		movementAttempted = true
	case key.Rune == 'w':
		moveErr = cursor.MoveWordForward(buffer, count, editor.CharClass)
		movementAttempted = true
	case key.Rune == 'e':
		moveErr = cursor.MoveWordToEnd(buffer, count, editor.CharClass)
		movementAttempted = true
	case key.Rune == 'b':
		moveErr = cursor.MoveWordBackward(buffer, count, editor.CharClass)
		movementAttempted = true
	case key.Rune == 'G':
		cursor.moveToLine(buffer, lineCount)
		movementAttempted = true
	case key.Key == KeyEnter:
		moveErr = cursor.MoveDownToFirstNonBlank(buffer, count)
		movementAttempted = true
	case key.Rune == ';':
		repeatCharSearch(cs, editor, buffer, count, false)
		*cursor = buffer.GetCursor()
		movementAttempted = true
	case key.Rune == ',':
		repeatCharSearch(cs, editor, buffer, count, true)
		*cursor = buffer.GetCursor()
		movementAttempted = true
	case key.Rune == '/':
		editor.SetSearchMode()
		earlyReturn = true
	case key.Rune == '?':
		editor.SetBackwardSearchMode()
		earlyReturn = true
	case key.Rune == 'n':
		*cursor = editor.NextSearchResult()
		movementAttempted = true
	case key.Rune == 'N':
		*cursor = editor.PreviousSearchResult()
		movementAttempted = true
	case key.Rune == '*':
		*cursor = editor.SearchWordUnderCursor(false)
		movementAttempted = true
	case key.Rune == '#':
		*cursor = editor.SearchWordUnderCursor(true)
		movementAttempted = true
	}
	return
}

// exitVisualToNormal is <Esc> in visual mode. Unlike leaving with v or V, it
// also makes the column j and k go back to the one the cursor ends on, which
// differs from Preferred after j or k onto a shorter line, as Vim.
func exitVisualToNormal(editor Editor, buffer Buffer) {
	editor.SetNormalMode()
	endVisualOperator(buffer)
}

// swapVisualEnds moves the cursor to anchor and returns the new anchor, the
// old cursor position, as Vim's o and O (O only differs in blockwise mode).
// Both ends keep their columns, also in visual line mode, and j and k go
// back to the column the cursor lands on.
func swapVisualEnds(editor Editor, buffer Buffer, anchor Position) Position {
	cursor := buffer.GetCursor()
	old := cursor.Position
	cursor.Position = anchor
	cursor.Preferred = anchor.Col
	buffer.SetCursor(cursor)
	state := editor.GetState()
	state.VisualStart = old
	editor.SetState(state)
	return old
}

// visualAnchor is a visual mode, whose anchor carries over when switching
// between v and V: Vim keeps VIsual (and curswant) through the switch.
type visualAnchor interface {
	setAnchor(editor Editor, anchor Position)
}

func (m *visualMode) setAnchor(editor Editor, anchor Position) {
	m.startPos = anchor
	setVisualStart(editor, anchor)
}

func (m *visualLineMode) setAnchor(editor Editor, anchor Position) {
	m.startPos = anchor
	setVisualStart(editor, anchor)
}

func setVisualStart(editor Editor, anchor Position) {
	state := editor.GetState()
	state.VisualStart = anchor
	editor.SetState(state)
}

// endVisualOperator runs after a visual operator has placed the cursor in
// normal mode. The cursor goes onto the last character if it is after the end
// of the line (a deletion or a failed paste can leave it there), and j and k
// go back to the column it ends on, as Vim does after any operator.
func endVisualOperator(buffer Buffer) {
	cursor := buffer.GetCursor()
	cursor.Position.Col = min(cursor.Position.Col, lastCol(buffer, cursor.Position.Row, false))
	cursor.Preferred = cursor.Position.Col
	buffer.SetCursor(cursor)
}
