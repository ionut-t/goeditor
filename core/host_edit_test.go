package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// unclampedBuffer is a host Buffer that, unlike textBuffer, never clamps the
// cursor, so the editor has to.
type unclampedBuffer struct {
	Buffer
	cursor Cursor
}

func (b *unclampedBuffer) GetCursor() Cursor  { return b.cursor }
func (b *unclampedBuffer) SetCursor(c Cursor) { b.cursor = c }

// TestGetBufferEditsClampCursor checks that edits through GetBuffer() keep
// the cursor inside the text, as SetCursor does: on an existing line and no
// further than its end, with Preferred left as it is. The cursor is only
// clamped, not shifted with the text.
func TestGetBufferEditsClampCursor(t *testing.T) {
	tests := []struct {
		name    string
		content string
		cursor  Position
		edit    func(b Buffer)
		want    Position
	}{
		{"delete empties the cursor line", "abc\ndef\nghi", Position{2, 1},
			func(b Buffer) { require.Nil(t, b.DeleteRunesAt(2, 0, 3)) }, Position{2, 0}},
		{"delete shortens the cursor line", "abcdef", Position{0, 5},
			func(b Buffer) { require.Nil(t, b.DeleteRunesAt(0, 2, 3)) }, Position{0, 3}},
		{"delete removes the cursor line", "a\nhello", Position{1, 4},
			func(b Buffer) { require.Nil(t, b.DeleteRunesAt(0, 1, 6)) }, Position{0, 1}},
		{"delete before the cursor in range", "abcdef", Position{0, 2},
			func(b Buffer) { require.Nil(t, b.DeleteRunesAt(0, 4, 2)) }, Position{0, 2}},
		{"insert doesn't shift the cursor down", "abc\ndef", Position{1, 2},
			func(b Buffer) { require.NoError(t, b.InsertRunesAt(0, 0, []rune("x\ny"))) }, Position{1, 2}},
		{"insert splits the cursor line", "abcdef", Position{0, 5},
			func(b Buffer) { require.NoError(t, b.InsertRunesAt(0, 1, []rune("\n"))) }, Position{0, 1}},
		{"failed edit leaves the cursor", "abc", Position{0, 2},
			func(b Buffer) { require.NotNil(t, b.DeleteRunesAt(5, 0, 1)) }, Position{0, 2}},
		{"SetContent with fewer lines", "abc\ndef\nghi", Position{2, 2},
			func(b Buffer) { b.SetContent([]byte("x\ny")) }, Position{1, 1}},
		{"SetContent with nothing", "abc\ndef", Position{1, 2},
			func(b Buffer) { b.SetContent(nil) }, Position{0, 0}},
	}
	for _, tt := range tests {
		for _, unclamped := range []bool{false, true} {
			name := tt.name
			if unclamped {
				name += ", buffer that doesn't clamp"
			}
			t.Run(name, func(t *testing.T) {
				e := newTestEditor(tt.content)
				if unclamped {
					e.SetBuffer(&unclampedBuffer{Buffer: NewBufferFromBytes([]byte(tt.content))})
				}
				b := e.GetBuffer()
				b.SetCursor(Cursor{Position: tt.cursor, Preferred: 7})
				tt.edit(b)
				assert.Equal(t, Cursor{Position: tt.want, Preferred: 7}, b.GetCursor())
			})
		}
	}
}

// TestHostEditKeepsCursorOnText checks the cursor after a host edits the text
// behind it through GetBuffer(). Expected results are from Vim 9.2, editing
// with setline() between normal-mode commands.
func TestHostEditKeepsCursorOnText(t *testing.T) {
	tests := []struct {
		name    string
		content string
		before  string
		edit    func(b Buffer)
		after   string
		want    string
		wantPos Position
	}{
		{"cursor line emptied", "abc\ndef\nghi", "Gl",
			func(b Buffer) { require.Nil(t, b.DeleteRunesAt(2, 0, 3)) },
			"", "abc\ndef\n", Position{2, 0}},
		{"then k keeps the column", "abc\ndef\nghi", "Gl",
			func(b Buffer) { require.Nil(t, b.DeleteRunesAt(2, 0, 3)) },
			"k", "abc\ndef\n", Position{1, 1}},
		{"x after the line is shortened under $", "abc\ndefgh", "$",
			func(b Buffer) { require.Nil(t, b.DeleteRunesAt(0, 2, 1)) },
			"x", "a\ndefgh", Position{0, 0}},
		{"x sets the column", "abc\ndefgh", "$",
			func(b Buffer) { require.Nil(t, b.DeleteRunesAt(0, 2, 1)) },
			"xj", "a\ndefgh", Position{1, 0}},
		{"j goes back to the column", "abcd\ndefgh", "3l",
			func(b Buffer) { require.Nil(t, b.DeleteRunesAt(0, 2, 2)) },
			"j", "ab\ndefgh", Position{1, 3}},
	}
	for _, tt := range tests {
		for _, unclamped := range []bool{false, true} {
			name := tt.name
			if unclamped {
				name += ", buffer that doesn't clamp"
			}
			t.Run(name, func(t *testing.T) {
				e := newTestEditor(tt.content)
				if unclamped {
					e.SetBuffer(&unclampedBuffer{Buffer: NewBufferFromBytes([]byte(tt.content))})
				}
				keys(e, []rune(tt.before)...)
				tt.edit(e.GetBuffer())
				keys(e, []rune(tt.after)...)
				assert.Equal(t, tt.want, content(e))
				assert.Equal(t, tt.wantPos, cursorPos(e))
			})
		}
	}
}

// TestHostEditInInsertMode checks that in insert mode the cursor may stay
// after the last character of a line the host shortened.
func TestHostEditInInsertMode(t *testing.T) {
	e := newTestEditor("abcdef")
	keys(e, 'A')
	require.Nil(t, e.GetBuffer().DeleteRunesAt(0, 2, 4))
	assert.Equal(t, Position{0, 2}, cursorPos(e))
	keys(e, 'x')
	assert.Equal(t, "abx", content(e))
	assert.Equal(t, Position{0, 3}, cursorPos(e))
}

// deleteLastLine is a host edit that removes the last line of the text.
func deleteLastLine(t *testing.T, e Editor) {
	t.Helper()
	b := e.GetBuffer()
	last := b.LineCount() - 1
	require.Nil(t, b.DeleteRunesAt(last-1, b.LineRuneCount(last-1), 1+b.LineRuneCount(last)))
}

// TestHostEditClampsVisualAnchor checks that when a host changes the text in
// visual mode, the anchor stays inside it as the cursor does, so the next
// operator acts on text that exists. The anchor's column on a deleted and on a
// split line is from Vim 9.2.
func TestHostEditClampsVisualAnchor(t *testing.T) {
	tests := []struct {
		name       string
		content    string
		before     string
		edit       func(t *testing.T, e Editor)
		wantAnchor Position
		after      string
		want       string
		wantReg    string // the clipboard starts as "REG"; anyReg skips the check
		wantPos    Position
	}{
		{
			name:       "V y on a deleted line",
			content:    "a\nb\nc",
			before:     "jjV",
			edit:       deleteLastLine,
			wantAnchor: Position{1, 0},
			after:      "y",
			want:       "a\nb",
			wantReg:    "b\n",
			wantPos:    Position{1, 0},
		},
		{
			name:       "v y on a deleted line",
			content:    "a\nb\nc",
			before:     "jjv",
			edit:       deleteLastLine,
			wantAnchor: Position{1, 0},
			after:      "y",
			want:       "a\nb",
			wantReg:    "b",
			wantPos:    Position{1, 0},
		},
		{
			name:       "V d on a deleted line",
			content:    "a\nb\nc",
			before:     "jjV",
			edit:       deleteLastLine,
			wantAnchor: Position{1, 0},
			after:      "d",
			want:       "a",
			wantReg:    "b\n",
			wantPos:    Position{0, 0},
		},
		{
			name:       "v d on a deleted line",
			content:    "a\nb\nc",
			before:     "jjv",
			edit:       deleteLastLine,
			wantAnchor: Position{1, 0},
			after:      "d",
			want:       "a\n",
			wantReg:    "b",
			wantPos:    Position{1, 0},
		},
		{
			name:       "V U on a deleted line",
			content:    "a\nb\nc",
			before:     "jjV",
			edit:       deleteLastLine,
			wantAnchor: Position{1, 0},
			after:      "U",
			want:       "a\nB",
			wantReg:    "REG",
			wantPos:    Position{1, 0},
		},
		{
			name:       "r already typed",
			content:    "a\nb\nc",
			before:     "jjvr",
			edit:       deleteLastLine,
			wantAnchor: Position{1, 0},
			after:      "x",
			want:       "a\nx",
			wantReg:    "REG",
			wantPos:    Position{1, 0},
		},
		{
			name:       "v y on a deleted line, anchor past column 0",
			content:    "abcd\nefgh\nijkl",
			before:     "jj$vgg0",
			edit:       deleteLastLine,
			wantAnchor: Position{1, 0},
			after:      "y",
			want:       "abcd\nefgh",
			wantReg:    "abcd\ne",
			wantPos:    Position{0, 0},
		},
		{
			name:    "anchor line shortened",
			content: "ab\ncdef",
			before:  "j$vgg0",
			edit: func(t *testing.T, e Editor) {
				require.Nil(t, e.GetBuffer().DeleteRunesAt(1, 1, 3))
			},
			wantAnchor: Position{1, 1},
			after:      "y",
			want:       "ab\nc",
			wantReg:    "ab\nc",
			wantPos:    Position{0, 0},
		},
		{
			name:    "v y on a split line",
			content: "abcdef",
			before:  "$v0",
			edit: func(t *testing.T, e Editor) {
				require.NoError(t, e.GetBuffer().InsertRunesAt(0, 1, []rune("\n")))
			},
			wantAnchor: Position{0, 1},
			after:      "y",
			want:       "a\nbcdef",
			wantReg:    "a\n",
			wantPos:    Position{0, 0},
		},
		{
			name:    "v d on a split line",
			content: "abcdef",
			before:  "$v0",
			edit: func(t *testing.T, e Editor) {
				require.NoError(t, e.GetBuffer().InsertRunesAt(0, 1, []rune("\n")))
			},
			wantAnchor: Position{0, 1},
			after:      "d",
			want:       "bcdef",
			wantReg:    anyReg, // v$d drops the line break
			wantPos:    Position{0, 0},
		},
		{
			name:       "anchor still in the text",
			content:    "a\nb\nc",
			before:     "Vj",
			edit:       deleteLastLine,
			wantAnchor: Position{0, 0},
			after:      "y",
			want:       "a\nb",
			wantReg:    "a\nb\n",
			wantPos:    Position{0, 0},
		},
		{
			name:    "buffer SetContent",
			content: "a\nb\nc",
			before:  "jjV",
			edit: func(_ *testing.T, e Editor) {
				e.GetBuffer().SetContent([]byte("x"))
			},
			wantAnchor: Position{0, 0},
			after:      "y",
			want:       "x",
			wantReg:    "x\n",
			wantPos:    Position{0, 0},
		},
		{
			name:    "editor SetContent",
			content: "a\nb\nc",
			before:  "jjV",
			edit: func(_ *testing.T, e Editor) {
				e.SetContent([]byte("x"))
			},
			wantAnchor: Position{0, 0},
			after:      "y",
			want:       "x",
			wantReg:    "x\n",
			wantPos:    Position{0, 0},
		},
		{
			name:    "undo",
			content: "a\nb",
			before:  "yyGpV",
			edit: func(t *testing.T, e Editor) {
				_, err := e.Undo()
				require.NoError(t, err)
			},
			wantAnchor: Position{1, 0},
			after:      "y",
			want:       "a\nb",
			wantReg:    "b\n",
			wantPos:    Position{1, 0},
		},
		{
			name:    "redo",
			content: "a\nb\nc",
			before:  "GdduGV",
			edit: func(t *testing.T, e Editor) {
				_, err := e.Redo()
				require.NoError(t, err)
			},
			wantAnchor: Position{1, 0},
			after:      "y",
			want:       "a\nb",
			wantReg:    "b\n",
			wantPos:    Position{1, 0},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e, cb := newTestEditorWithClipboard(tt.content)
			typeKeys(t, e, tt.before)
			cb.content = "REG"

			tt.edit(t, e)
			assert.Equal(t, tt.wantAnchor, e.GetState().VisualStart, "anchor")

			typeKeys(t, e, tt.after)
			assert.Equal(t, tt.want, content(e))
			if tt.wantReg != anyReg {
				assert.Equal(t, tt.wantReg, cb.content, "register")
			}
			assert.Equal(t, tt.wantPos, cursorPos(e))
			assert.Equal(t, NormalMode, e.GetMode().Name())
		})
	}
}

// TestHostEditThenSwapVisualEnds checks that o goes to the clamped anchor.
func TestHostEditThenSwapVisualEnds(t *testing.T) {
	e := newTestEditor("a\nb\nc")
	typeKeys(t, e, "jjVgg")
	deleteLastLine(t, e)
	keys(e, 'o')
	assert.Equal(t, Position{1, 0}, cursorPos(e))
	assert.Equal(t, Position{0, 0}, e.GetState().VisualStart)
}

// TestHostEditKeepsSelectionReset checks that a host edit doesn't bring back
// a selection the host cleared with ResetSelection.
func TestHostEditKeepsSelectionReset(t *testing.T) {
	e := newTestEditor("abc")
	keys(e, 'v')
	e.ResetSelection()
	require.Nil(t, e.GetBuffer().DeleteRunesAt(0, 0, 1))
	assert.Equal(t, Position{-1, -1}, e.GetState().VisualStart)
}

// TestHostEditClampsHostSelection checks that a selection the host set itself,
// outside visual mode, is clamped too.
func TestHostEditClampsHostSelection(t *testing.T) {
	e := newTestEditor("a\nb\nc")
	state := e.GetState()
	state.VisualStart = Position{2, 0}
	e.SetState(state)
	deleteLastLine(t, e)
	assert.Equal(t, Position{1, 0}, e.GetState().VisualStart)
}

// noLinesBuffer is a host Buffer that has no lines when empty, where
// textBuffer has one, and so no row to ask about.
type noLinesBuffer struct {
	Buffer
	t *testing.T
}

func (b noLinesBuffer) LineCount() int { return 0 }
func (b noLinesBuffer) LineRuneCount(row int) int {
	b.t.Errorf("LineRuneCount(%d) on a buffer with no lines", row)
	return 0
}

// TestSetBufferWithoutLinesInVisualMode checks that clamping the anchor
// doesn't ask an empty host buffer for a line.
func TestSetBufferWithoutLinesInVisualMode(t *testing.T) {
	e := newTestEditor("a\nb")
	keys(e, 'j', 'v')
	e.SetBuffer(noLinesBuffer{Buffer: NewBuffer(), t: t})
	assert.Equal(t, Position{0, 0}, e.GetState().VisualStart)
}
