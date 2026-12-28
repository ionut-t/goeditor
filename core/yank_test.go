package core

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestYankLine tests 'yy' — yank current line (line-wise, includes trailing newline).
func TestYankLine(t *testing.T) {
	t.Run("single line", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("hello")
		keys(e, 'y', 'y')
		assert.Equal(t, "hello\n", cb.content)
		assert.Equal(t, Position{0, 0}, cursorPos(e))
	})

	t.Run("second of two lines", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("first\nsecond")
		keys(e, 'j', 'y', 'y')
		assert.Equal(t, "second\n", cb.content)
		assert.Equal(t, Position{1, 0}, cursorPos(e))
	})

	t.Run("count: 2yy", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("one\ntwo\nthree")
		keys(e, '2', 'y', 'y')
		assert.Equal(t, "one\ntwo\n", cb.content)
		assert.Equal(t, Position{0, 0}, cursorPos(e))
	})
}

// TestYankWord tests 'yw' — yank to start of next word (exclusive).
func TestYankWord(t *testing.T) {
	t.Run("full first word including trailing space", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("hello world")
		keys(e, 'y', 'w')
		assert.Equal(t, "hello ", cb.content)
		assert.Equal(t, Position{0, 0}, cursorPos(e))
	})

	t.Run("mid-word yanks to start of next word", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("hello world")
		keys(e, 'l', 'l', 'y', 'w')
		// from col 2, MoveWordForward lands on col 6; exclusive → yank "llo "
		assert.Equal(t, "llo ", cb.content)
		assert.Equal(t, Position{0, 2}, cursorPos(e))
	})

	t.Run("count: 2yw", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("one two three")
		keys(e, '2', 'y', 'w')
		assert.Equal(t, "one two ", cb.content)
		assert.Equal(t, Position{0, 0}, cursorPos(e))
	})

	// Vim 9.2: the last word stops at the end of its line, and an empty line
	// is yanked linewise.
	seq := keySeq
	runDollarCases(t, []dollarCase{
		{name: "last word of a line", content: "abc def\nab", keys: seq("wyw"), want: Position{0, 4}, yanked: "def"},
		{name: "2yw crosses the line", content: "abc def\nab cd", keys: seq("w2yw"), want: Position{0, 4}, yanked: "def\nab "},
		{name: "2yw onto an empty line", content: "abc def\n\nx", keys: seq("w2yw"), want: Position{0, 4}, yanked: "def\n"},
		{name: "trailing blanks", content: "abc def  \nab", keys: seq("wyw"), want: Position{0, 4}, yanked: "def  "},
		{name: "count past the end of the buffer", content: "abc def\nab", keys: seq("w5yw"), want: Position{0, 4}, yanked: "def\nab"},
		{name: "2yw from the line start stays charwise", content: "abc\ndef\nghi", keys: seq("2yw"), want: Position{0, 0}, yanked: "abc\ndef"},
		{name: "last line", content: "ab\nabc def", keys: seq("jwyw"), want: Position{1, 4}, yanked: "def"},
		{name: "empty line is yanked linewise", content: "abc\n\ndef", keys: seq("jyw"), want: Position{1, 0}, yanked: "\n"},
		{name: "yW on the last WORD of a line", content: "abc d.f\nab", keys: seq("wyW"), want: Position{0, 4}, yanked: "d.f"},
		{name: "yW with trailing blanks", content: "abc d.f  \nab", keys: seq("wyW"), want: Position{0, 4}, yanked: "d.f  "},
		{name: "2yw over a blank line", content: "abc\n  \nx y", keys: seq("2yw"), want: Position{0, 0}, yanked: "abc\n  \nx "},

		// Other motions: an end in column 0 ends at the end of the line above,
		// linewise from the indent; e goes to the end of the buffer.
		{name: "yb from column 0 is linewise", content: "abc\ndef", keys: seq("jyb"), want: Position{0, 0}, yanked: "abc\n"},
		{name: "ye past the last word", content: "foobar\n   ", keys: seq("$ye"), want: Position{0, 5}, yanked: "r\n   "},
		{name: "2ye from the indent stays charwise", content: "  a\nbc", keys: seq("w2ye"), want: Position{0, 2}, yanked: "a\nbc"},
		{name: "y} from the line start is linewise", content: "abc\ndef\n\nx", keys: seq("y}"), want: Position{0, 0}, yanked: "abc\ndef\n"},
		{name: "y} from mid-line", content: "abc\ndef\n\nx", keys: seq("ly}"), want: Position{0, 1}, yanked: "bc\ndef"},
		{name: "y{ from column 0 is linewise", content: "x\n\nabc\ndef", keys: seq("Gy{"), want: Position{1, 0}, yanked: "\nabc\n"},
		{name: "y% from the indent stays charwise", content: "  (abc\ndef)", keys: seq("wy%"), want: Position{0, 2}, yanked: "(abc\ndef)"},
	})
}

// TestYankWordBackward tests 'yb' — yank to start of previous word (exclusive).
func TestYankWordBackward(t *testing.T) {
	t.Run("from end of word", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("hello world")
		// 'e' moves to col 4 (end of "hello")
		keys(e, 'e', 'y', 'b')
		// MoveWordBackward goes to col 0; exclusive → yank "hell"
		assert.Equal(t, "hell", cb.content)
		// yb moves cursor to the start of the yanked range (Vim behaviour)
		assert.Equal(t, Position{0, 0}, cursorPos(e))
	})

	t.Run("from mid second word", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("hello world")
		// w→col6, l→col7, l→col8
		keys(e, 'w', 'l', 'l', 'y', 'b')
		// MoveWordBackward from col 8 → col 6; exclusive → yank "wo"
		assert.Equal(t, "wo", cb.content)
		// yb moves cursor to the start of the yanked range (Vim behaviour)
		assert.Equal(t, Position{0, 6}, cursorPos(e))
	})
}

// TestYankToWordEnd tests 'ye' — yank to end of word (inclusive).
func TestYankToWordEnd(t *testing.T) {
	t.Run("from start of word", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("hello world")
		keys(e, 'y', 'e')
		assert.Equal(t, "hello", cb.content)
		assert.Equal(t, Position{0, 0}, cursorPos(e))
	})

	t.Run("mid-word", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("hello world")
		keys(e, 'l', 'y', 'e')
		// MoveWordToEnd from col 1 → col 4; inclusive → yank "ello"
		assert.Equal(t, "ello", cb.content)
		assert.Equal(t, Position{0, 1}, cursorPos(e))
	})

	t.Run("count: 2ye", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("one two three")
		keys(e, '2', 'y', 'e')
		// MoveWordToEnd count=2 from col 0 → col 6; inclusive → yank "one two"
		assert.Equal(t, "one two", cb.content)
		assert.Equal(t, Position{0, 0}, cursorPos(e))
	})
}

// TestYankToEndOfLine tests 'y$' — yank to end of line.
func TestYankToEndOfLine(t *testing.T) {
	t.Run("from start", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("hello world")
		_ = e.HandleKey(KeyEvent{Rune: 'y'})
		_ = e.HandleKey(KeyEvent{Rune: '$'})
		assert.Equal(t, "hello world", cb.content)
		assert.Equal(t, Position{0, 0}, cursorPos(e))
	})

	t.Run("from mid-line", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("hello world")
		keys(e, 'w')
		_ = e.HandleKey(KeyEvent{Rune: 'y'})
		_ = e.HandleKey(KeyEvent{Rune: '$'})
		assert.Equal(t, "world", cb.content)
		assert.Equal(t, Position{0, 6}, cursorPos(e))
	})
}

// TestYankInsideWord tests 'yiw' — yank inside word.
func TestYankInsideWord(t *testing.T) {
	t.Run("from start of word", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("hello world")
		keys(e, 'y', 'i', 'w')
		assert.Equal(t, "hello", cb.content)
		assert.Equal(t, Position{0, 0}, cursorPos(e))
	})

	t.Run("from mid-word", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("hello world")
		keys(e, 'l', 'l', 'y', 'i', 'w')
		assert.Equal(t, "hello", cb.content)
		assert.Equal(t, Position{0, 0}, cursorPos(e))
	})
}

// TestYankAroundWord tests 'yaw' — yank around word (includes surrounding space).
func TestYankAroundWord(t *testing.T) {
	t.Run("first word includes trailing space", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("hello world")
		keys(e, 'y', 'a', 'w')
		assert.Equal(t, "hello ", cb.content)
		assert.Equal(t, Position{0, 0}, cursorPos(e))
	})

	t.Run("middle word includes trailing space", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("one two three")
		keys(e, 'w', 'y', 'a', 'w')
		assert.Equal(t, "two ", cb.content)
	})
}

// TestYankInsideParagraph tests 'yip' — yank inside paragraph (linewise).
func TestYankInsideParagraph(t *testing.T) {
	t.Run("yanks all lines of the paragraph with trailing newline", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("hello\nworld\n\nfoo")
		keys(e, 'y', 'i', 'p')
		assert.Equal(t, "hello\nworld\n", cb.content)
		assert.Equal(t, "hello\nworld\n\nfoo", content(e)) // buffer unchanged
	})

	t.Run("from mid-paragraph yanks the whole block", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("one\ntwo\nthree\n\nfoo")
		keys(e, 'j', 'y', 'i', 'p') // cursor on row 1
		assert.Equal(t, "one\ntwo\nthree\n", cb.content)
	})

	t.Run("on blank line yanks the blank line", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("hello\n\nworld")
		keys(e, 'j', 'y', 'i', 'p') // cursor on blank row 1
		assert.Equal(t, "\n", cb.content)
		assert.Equal(t, "hello\n\nworld", content(e)) // buffer unchanged
	})
}

// TestYankAroundParagraph tests 'yap' — yank around paragraph (block + surrounding blanks, linewise).
func TestYankAroundParagraph(t *testing.T) {
	t.Run("includes trailing blank lines", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("hello\nworld\n\n\nfoo")
		keys(e, 'y', 'a', 'p')
		assert.Equal(t, "hello\nworld\n\n\n", cb.content)
	})

	t.Run("no trailing blanks: absorbs leading blank lines", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("foo\n\nhello\nworld")
		keys(e, 'j', 'j', 'y', 'a', 'p') // cursor on row 2
		assert.Equal(t, "\nhello\nworld\n", cb.content)
	})
}

// TestYankToBufferStart tests 'ygg' — yank from the first line to and including the cursor line.
func TestYankToBufferStart(t *testing.T) {
	t.Run("ygg yanks from first line to cursor line", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("one\ntwo\nthree")
		keys(e, 'j', 'j') // cursor on row 2
		keys(e, 'y', 'g', 'g')
		assert.Equal(t, "one\ntwo\nthree\n", cb.content)
		assert.Equal(t, "one\ntwo\nthree", content(e)) // buffer unchanged
		assert.Equal(t, Position{0, 0}, cursorPos(e))
	})
}

// TestYankToEndOfBuffer tests 'yG' — yank from current line to end of buffer.
func TestYankToEndOfBuffer(t *testing.T) {
	t.Run("from first line yanks entire buffer", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("one\ntwo\nthree")
		keys(e, 'y', 'G')
		assert.Equal(t, "one\ntwo\nthree\n", cb.content)
		assert.Equal(t, "one\ntwo\nthree", content(e))
		assert.Equal(t, Position{0, 0}, cursorPos(e))
	})

	t.Run("from middle line yanks to end", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("one\ntwo\nthree")
		keys(e, 'j')
		keys(e, 'y', 'G')
		assert.Equal(t, "two\nthree\n", cb.content)
		assert.Equal(t, "one\ntwo\nthree", content(e))
		assert.Equal(t, Position{1, 0}, cursorPos(e))
	})

	t.Run("from last line yanks only that line", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("one\ntwo\nthree")
		keys(e, 'G')
		keys(e, 'y', 'G')
		assert.Equal(t, "three\n", cb.content)
		assert.Equal(t, Position{2, 0}, cursorPos(e))
	})

	t.Run("count: y2G yanks down to line 2, cursor stays", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("one\ntwo\nthree")
		keys(e, 'y', '2', 'G')
		assert.Equal(t, "one\ntwo\n", cb.content)
		assert.Equal(t, Position{0, 0}, cursorPos(e))
	})

	t.Run("count: y1G yanks up to line 1, cursor moves there", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("one\ntwo\nthree")
		keys(e, 'G', 'y', '1', 'G')
		assert.Equal(t, "one\ntwo\nthree\n", cb.content)
		assert.Equal(t, Position{0, 0}, cursorPos(e))
	})
}

// TestYankInsideBrackets tests yi(/ya(, yib/yaB, yi"/ya" and related aliases.
func TestYankInsideBrackets(t *testing.T) {
	t.Run("yi( yanks content inside parens into register", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("(hello)")
		keys(e, 'l', 'l')
		keys(e, 'y', 'i', '(')
		assert.Equal(t, "hello", cb.content)
		assert.Equal(t, Position{0, 1}, cursorPos(e))
	})

	t.Run("ya( yanks including parens", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("(hi)")
		keys(e, 'l')
		keys(e, 'y', 'a', '(')
		assert.Equal(t, "(hi)", cb.content)
	})

	t.Run(`yi" yanks content inside double quotes`, func(t *testing.T) {
		e, cb := newTestEditorWithClipboard(`"world"`)
		keys(e, 'l', 'l')
		keys(e, 'y', 'i', '"')
		assert.Equal(t, "world", cb.content)
	})

	t.Run("yib is alias for yi(", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("(test)")
		keys(e, 'l')
		keys(e, 'y', 'i', 'b')
		assert.Equal(t, "test", cb.content)
	})

	t.Run("yiB yanks inside curly braces", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("{data}")
		keys(e, 'l', 'l')
		keys(e, 'y', 'i', 'B')
		assert.Equal(t, "data", cb.content)
	})

	t.Run("yi( across multiple lines", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("(\n  hello\n)")
		keys(e, 'j', 'l', 'l')
		keys(e, 'y', 'i', '(')
		// As Vim, the block ends at the start of the ')' line, so it's linewise.
		assert.Equal(t, "  hello\n", cb.content)
	})
}

// TestYankOperatorMotions tests the yank variants of the h/l/0/j/k/ge motions.
func TestYankOperatorMotions(t *testing.T) {
	t.Run("yl yanks char under cursor", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("hello")
		keys(e, 'y', 'l')
		assert.Equal(t, "h", cb.content)
		assert.Equal(t, "hello", content(e))
		assert.Equal(t, Position{0, 0}, cursorPos(e))
	})

	t.Run("y0 yanks back to line start", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("hello")
		keys(e, '$', 'y', '0')
		assert.Equal(t, "hell", cb.content)
		assert.Equal(t, Position{0, 0}, cursorPos(e))
	})

	t.Run("yj yanks current and next line", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("one\ntwo\nthree")
		keys(e, 'y', 'j')
		assert.Equal(t, "one\ntwo\n", cb.content)
		assert.Equal(t, Position{0, 0}, cursorPos(e))
	})

	t.Run("yk yanks current and previous line, cursor moves up", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("one\ntwo\nthree")
		keys(e, 'j', 'y', 'k')
		assert.Equal(t, "one\ntwo\n", cb.content)
		assert.Equal(t, Position{0, 0}, cursorPos(e))
	})

	t.Run("yge yanks back to end of previous word inclusive", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("hello world")
		keys(e, 'w', 'y', 'g', 'e')
		assert.Equal(t, "o w", cb.content)
		assert.Equal(t, Position{0, 4}, cursorPos(e))
	})

	t.Run("count after operator: y2j", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("one\ntwo\nthree")
		keys(e, 'y', '2', 'j')
		assert.Equal(t, "one\ntwo\nthree\n", cb.content)
	})
}

// TestYankWORDMotions tests 'yW', 'yE', 'yB', 'y%' — WORD and bracket yank motions.
func TestYankWORDMotions(t *testing.T) {
	t.Run("yW yanks WORD including punctuation and trailing space", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("foo-bar baz")
		keys(e, 'y', 'W')
		assert.Equal(t, "foo-bar ", cb.content)
	})

	t.Run("yE yanks to end of WORD inclusive", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("foo-bar baz")
		keys(e, 'y', 'E')
		assert.Equal(t, "foo-bar", cb.content)
	})

	t.Run("yB yanks WORD backward", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("foo-bar baz")
		keys(e, 'W', 'y', 'B')
		assert.Equal(t, "foo-bar ", cb.content)
	})

	t.Run("y% yanks through matching bracket", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("(foo) bar")
		keys(e, 'y', '%')
		assert.Equal(t, "(foo)", cb.content)
	})

	t.Run("y2aw yanks two words", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("one two three")
		keys(e, 'y', '2', 'a', 'w')
		assert.Equal(t, "one two ", cb.content)
	})
}

var errClipboardWrite = errors.New("clipboard write failed")

type failWriteClipboard struct{}

func (failWriteClipboard) Write(string) error    { return errClipboardWrite }
func (failWriteClipboard) Read() (string, error) { return "", nil }

// TestYankClipboardWriteError checks that a failing clipboard write is wrapped,
// so callers can match the underlying error with errors.Is.
func TestYankClipboardWriteError(t *testing.T) {
	t.Run("yankText", func(t *testing.T) {
		e := New(failWriteClipboard{})
		e.SetContent([]byte("hello"))
		err := yankText(e, textIn(e.GetBuffer(), Position{}, Position{Col: 4}, registerCharwise))
		require.Error(t, err)
		assert.ErrorIs(t, err, errClipboardWrite)
		assert.EqualError(t, err, "failed to copy to clipboard: clipboard write failed")
	})

	t.Run("yw", func(t *testing.T) {
		e := New(failWriteClipboard{})
		e.SetContent([]byte("hello world"))
		var err *EditorError
		for _, r := range "yw" {
			err = e.HandleKey(KeyEvent{Rune: r})
		}
		require.NotNil(t, err)
		assert.Equal(t, ErrFailedToYankId, err.ID())
		assert.ErrorIs(t, err, errClipboardWrite)
	})
}

// TestYankHighlightRange checks that State.YankHighlight holds the text the
// yank took, while whole characters are drawn highlighted.
func TestYankHighlightRange(t *testing.T) {
	t.Run("starting on a composing character", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("a\u0301bc")
		typeKeys(t, e, "$yTa")
		assert.Equal(t, "\u0301b", cb.content)
		assert.Equal(t, Range{Start: Position{0, 1}, End: Position{0, 2}, Type: SelectionCharacter}, e.GetState().YankHighlight)
		assert.Equal(t, SelectionCharacter, e.GetSelectionStatus(Position{0, 0}), "the base is drawn with its mark")
		assert.Equal(t, Position{0, 0}, cursorPos(e))
	})

	t.Run("an empty yank clears it", func(t *testing.T) {
		e, cb := newTestEditorWithClipboard("abc\ndef")
		typeKeys(t, e, "yy")
		require.Equal(t, SelectionLine, e.GetState().YankHighlight.Type)
		typeKeys(t, e, "y0")
		assert.Empty(t, cb.content)
		assert.Equal(t, Range{}, e.GetState().YankHighlight)
		assert.Equal(t, SelectionNone, e.GetSelectionStatus(Position{0, 0}))
	})
}

// TestEmptyYankWriteErrorClearsHighlight checks that a failed empty yank
// clears the previous yank's highlight, as any other failed yank does.
func TestEmptyYankWriteErrorClearsHighlight(t *testing.T) {
	clip := &toggleClipboard{}
	e := New(clip)
	e.SetContent([]byte("abc"))
	typeKeys(t, e, "yy")
	require.Equal(t, SelectionLine, e.GetState().YankHighlight.Type)

	clip.fail = true
	require.Nil(t, e.HandleKey(KeyEvent{Rune: 'y'}))
	err := e.HandleKey(KeyEvent{Rune: '0'})
	require.NotNil(t, err)
	assert.Equal(t, ErrFailedToYankId, err.ID())
	assert.Equal(t, Range{}, e.GetState().YankHighlight)
}

// toggleClipboard fails its writes while fail is set.
type toggleClipboard struct {
	content string
	fail    bool
}

func (c *toggleClipboard) Write(s string) error {
	if c.fail {
		return errClipboardWrite
	}
	c.content = s
	return nil
}
func (c *toggleClipboard) Read() (string, error) { return c.content, nil }
