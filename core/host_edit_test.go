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

// TestHostEditClampsVisualAnchor checks that when a host changes the text in
// visual mode, the anchor stays inside it as the cursor does, so the next
// operator acts on lines that exist.
func TestHostEditClampsVisualAnchor(t *testing.T) {
	deleteLastLine := func(e Editor) {
		b := e.GetBuffer()
		last := b.LineCount() - 1
		end := b.LineRuneCount(last - 1)
		require.Nil(t, b.DeleteRunesAt(last-1, end, 1+b.LineRuneCount(last)))
	}
	tests := []struct {
		name       string
		content    string
		before     string
		edit       func(e Editor)
		wantAnchor Position
		after      string
		want       string
		wantReg    string
		wantPos    Position
	}{
		{"V y on a deleted line", "a\nb\nc", "jjV", deleteLastLine,
			Position{1, 0}, "y", "a\nb", "b\n", Position{1, 0}},
		{"v y on a deleted line", "a\nb\nc", "jjv", deleteLastLine,
			Position{1, 0}, "y", "a\nb", "b", Position{1, 0}},
		{"V d on a deleted line", "a\nb\nc", "jjV", deleteLastLine,
			Position{1, 0}, "d", "a", "b\n", Position{0, 0}},
		{"v d on a deleted line", "a\nb\nc", "jjv", deleteLastLine,
			Position{1, 0}, "d", "a\n", "b", Position{1, 0}},
		{"V U on a deleted line", "a\nb\nc", "jjV", deleteLastLine,
			Position{1, 0}, "U", "a\nB", "REG", Position{1, 0}},
		{"o goes to the clamped anchor", "a\nb\nc", "jjVgg", deleteLastLine,
			Position{1, 0}, "oy", "a\nb", "a\nb\n", Position{0, 0}},
		{"r already typed", "a\nb\nc", "jjvr", deleteLastLine,
			Position{1, 0}, "x", "a\nx", "REG", Position{1, 0}},
		{"v y on a deleted line, anchor past column 0", "abcd\nefgh\nijkl", "jj$vgg0", deleteLastLine,
			Position{1, 0}, "y", "abcd\nefgh", "abcd\ne", Position{0, 0}},
		{"anchor line shortened", "ab\ncdef", "j$vgg0",
			func(e Editor) { require.Nil(t, e.GetBuffer().DeleteRunesAt(1, 1, 3)) },
			Position{1, 1}, "y", "ab\nc", "ab\nc", Position{0, 0}},
		{"anchor still in the text", "a\nb\nc", "Vj", deleteLastLine,
			Position{0, 0}, "y", "a\nb", "a\nb\n", Position{0, 0}},
		{"buffer SetContent", "a\nb\nc", "jjV",
			func(e Editor) { e.GetBuffer().SetContent([]byte("x")) },
			Position{0, 0}, "y", "x", "x\n", Position{0, 0}},
		{"editor SetContent", "a\nb\nc", "jjV",
			func(e Editor) { e.SetContent([]byte("x")) },
			Position{0, 0}, "y", "x", "x\n", Position{0, 0}},
		{"undo", "a\nb", "yyGpV",
			func(e Editor) { _, err := e.Undo(); require.NoError(t, err) },
			Position{1, 0}, "y", "a\nb", "b\n", Position{1, 0}},
		{"redo", "a\nb\nc", "GdduGV",
			func(e Editor) { _, err := e.Redo(); require.NoError(t, err) },
			Position{1, 0}, "y", "a\nb", "b\n", Position{1, 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e, cb := newTestEditorWithClipboard(tt.content)
			typeKeys(t, e, tt.before)
			if tt.wantReg == "REG" {
				cb.content = "REG"
			}
			tt.edit(e)
			assert.Equal(t, tt.wantAnchor, e.GetState().VisualStart, "anchor")
			typeKeys(t, e, tt.after)
			assert.Equal(t, tt.want, content(e))
			assert.Equal(t, tt.wantReg, cb.content, "register")
			assert.Equal(t, tt.wantPos, cursorPos(e))
			assert.Equal(t, NormalMode, e.GetMode().Name())
		})
	}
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
