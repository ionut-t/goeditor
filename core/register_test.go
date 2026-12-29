package core

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// registerBuf is the buffer the Vim 9.2 register probes start from, with
// the cursor at (0,0).
const registerBuf = "aa bb\ncc dd\nee ff\ngg"

// v and V show a charwise and a linewise register as the register tests
// compare them.
func v(text string) string { return fmt.Sprintf("%q v", text) }
func V(text string) string { return fmt.Sprintf("%q V", text) }

// showRegister shows r as v and V do; an empty register shows as "".
func showRegister(r register) string {
	if r.text == "" {
		return ""
	}
	if r.typ == registerLinewise {
		return V(r.text)
	}
	return v(r.text)
}

// registersOf returns the registers the store holds: "", "0, "1, "2, "3
// and "-.
func registersOf(e Editor) [6]string {
	regs := &e.(*editor).registers
	unnamed, _ := regs.get()
	return [6]string{
		showRegister(unnamed),
		showRegister(regs.yank),
		showRegister(regs.numbered[0]),
		showRegister(regs.numbered[1]),
		showRegister(regs.numbered[2]),
		showRegister(regs.small),
	}
}

// lastKeyErr types keys and returns the error of the last one. Every key
// before it must succeed, so an error can't hide behind a later key.
func lastKeyErr(t *testing.T, e Editor, notation string) *EditorError {
	t.Helper()
	events, err := ParseKeys(notation, e.MapLeader())
	require.NoError(t, err)
	var last *EditorError
	for i, k := range events {
		assert.Nil(t, last, "key %d of %q", i, notation)
		last = e.HandleKey(k)
	}
	return last
}

// TestRegisterRulesMatchVim checks the registers "", "0, "1, "2, "3 and "-
// after the keys against Vim 9.2 with no clipboard (an empty 'clipboard').
// Rows whose keys goeditor doesn't have yet are skipped with the reason.
func TestRegisterRulesMatchVim(t *testing.T) {
	type regs = [6]string // "", "0, "1, "2, "3, "-
	tests := []struct {
		name    string
		content string // registerBuf when empty
		keys    string
		text    *string // the buffer after the keys; not checked when nil
		regs    regs
		err     error // the error of the last key
		skip    string
	}{
		// A yank writes "0, never "1.
		{name: "yy", keys: "yy", regs: regs{V("aa bb\n"), V("aa bb\n")}},

		// Each delete shifts "1…"8 down one; "0 untouched.
		{
			name: "dd x3", keys: "dddddd", text: new("gg"),
			regs: regs{V("ee ff\n"), "", V("ee ff\n"), V("cc dd\n"), V("aa bb\n")},
		},

		// A charwise delete within one line goes to "-, not "1.
		{name: "dw", keys: "dw", regs: regs{v("aa "), "", "", "", "", v("aa ")}},
		{name: "x", keys: "x", regs: regs{v("a"), "", "", "", "", v("a")}},
		{name: "D", keys: "D", regs: regs{v("aa bb"), "", "", "", "", v("aa bb")}},
		{name: "cwX<Esc>", keys: "cwX<Esc>", text: new("X bb\ncc dd\nee ff\ngg"), regs: regs{v("aa"), "", "", "", "", v("aa")}},
		{name: "s", keys: "s<Esc>", regs: regs{v("a"), "", "", "", "", v("a")}},
		{name: "vld", keys: "vld", regs: regs{v("aa"), "", "", "", "", v("aa")}},
		{name: "vlx", keys: "vlx", regs: regs{v("aa"), "", "", "", "", v("aa")}},
		{name: "vlc", keys: "vlc<Esc>", regs: regs{v("aa"), "", "", "", "", v("aa")}},

		// Charwise across lines goes to "1.
		{name: "wd3w", keys: "wd3w", text: new("aa \nee ff\ngg"), regs: regs{v("bb\ncc dd"), "", v("bb\ncc dd")}},
		{name: "vjd", keys: "vjd", text: new("c dd\nee ff\ngg"), regs: regs{v("aa bb\nc"), "", v("aa bb\nc")}},

		// Linewise always goes to "1.
		{name: "dj", keys: "dj", regs: regs{V("aa bb\ncc dd\n"), "", V("aa bb\ncc dd\n")}},
		{name: "cc", keys: "cc<Esc>", regs: regs{V("aa bb\n"), "", V("aa bb\n")}},
		{name: "S", keys: "S<Esc>", regs: regs{V("aa bb\n"), "", V("aa bb\n")}},
		{name: "Vd", keys: "Vd", regs: regs{V("aa bb\n"), "", V("aa bb\n")}},
		{
			name: "vlD", keys: "vlD", text: new("cc dd\nee ff\ngg"),
			regs: regs{V("aa bb\n"), "", V("aa bb\n")}, skip: "visual D isn't implemented yet",
		},
		{
			name: "vlX", keys: "vlX", text: new("cc dd\nee ff\ngg"),
			regs: regs{V("aa bb\n"), "", V("aa bb\n")}, skip: "visual X isn't implemented yet",
		},
		{
			name: "vlS", keys: "vlS<Esc>", text: new("\ncc dd\nee ff\ngg"),
			regs: regs{V("aa bb\n"), "", V("aa bb\n")}, skip: "visual S isn't implemented yet",
		},

		// % ( ) ` / ? n N { } always use "1; within one line "- too. Vim's
		// d% on registerBuf finds no bracket, so it runs on one that has.
		{
			name: "d%", content: "(a b)\nx", keys: "d%", text: new("\nx"),
			regs: regs{v("(a b)"), "", v("(a b)"), "", "", v("(a b)")},
		},
		{
			name: "d}", content: "aa bb", keys: "d}", text: new(""),
			regs: regs{v("aa bb"), "", v("aa bb"), "", "", v("aa bb")},
		},
		{
			name: "d/b<CR>", keys: "d/b<CR>", text: new("bb\ncc dd\nee ff\ngg"),
			regs: regs{v("aa "), "", v("aa "), "", "", v("aa ")}, skip: "search motions after an operator aren't implemented yet",
		},
		{
			name: "dn", keys: "/b<CR>ggdn", text: new("bb\ncc dd\nee ff\ngg"),
			regs: regs{v("aa "), "", v("aa "), "", "", v("aa ")}, skip: "n after an operator isn't implemented yet",
		},
		{
			name: "wd?a<CR>", keys: "wd?a<CR>", text: new("abb\ncc dd\nee ff\ngg"),
			regs: regs{v("a "), "", v("a "), "", "", v("a ")}, skip: "search motions after an operator aren't implemented yet",
		},
		{
			name: "wd(", keys: "wd(", text: new("bb\ncc dd\nee ff\ngg"),
			regs: regs{v("aa "), "", v("aa "), "", "", v("aa ")}, skip: "sentence motions aren't implemented yet",
		},

		// A small delete doesn't shift the numbered registers.
		{name: "dd then x", keys: "ddx", regs: regs{v("c"), "", V("aa bb\n"), "", "", v("c")}},

		// "" points to the last register written.
		{
			name: "yy then dw then p", keys: "yydwp", text: new("baa b\ncc dd\nee ff\ngg"),
			regs: regs{v("aa "), V("aa bb\n"), "", "", "", v("aa ")},
		},

		// p with nothing yanked: E353.
		{name: "p with nothing yanked", keys: "p", text: new(registerBuf), err: ErrNothingInRegister},

		// Visual p puts the replaced text in "" and "-/"1, keeps "0; the
		// second paste puts it.
		{
			name: "yiwwviwp", keys: "yiwwviwp", text: new("aa aa\ncc dd\nee ff\ngg"),
			regs: regs{v("bb"), v("aa"), "", "", "", v("bb")},
		},
		{
			name: "yiwwviwp then wviwp", keys: "yiwwviwpwviwp", text: new("aa aa\nbb dd\nee ff\ngg"),
			regs: regs{v("cc"), v("aa"), "", "", "", v("cc")},
		},
		{
			name: "yyjVp", keys: "yyjVp", text: new("aa bb\naa bb\nee ff\ngg"),
			regs: regs{V("cc dd\n"), V("aa bb\n"), V("cc dd\n")},
		},

		// Visual P writes no register: it pastes aa twice.
		{
			name: "yiwwviwP then wviwP", keys: "yiwwviwPwviwP", text: new("aa aa\naa dd\nee ff\ngg"),
			regs: regs{v("aa"), v("aa")},
		},

		// Visual p from an empty register: the selection is deleted (and
		// stored, as any delete), then E353.
		{
			name: "viwp with nothing yanked", keys: "viwp", text: new(" bb\ncc dd\nee ff\ngg"),
			regs: regs{v("aa"), "", "", "", "", v("aa")}, err: ErrNothingInRegister,
		},
		{name: "viwP with nothing yanked", keys: "viwP", text: new(" bb\ncc dd\nee ff\ngg"), err: ErrNothingInRegister},

		// A yank over an empty range empties the register.
		{name: "yy then y0", keys: "yyy0", regs: regs{}},
		{name: "yy then y0p", keys: "yyy0p", text: new(registerBuf), regs: regs{}}, // puts nothing, no E353

		// A charwise register can end in a line break.
		{name: "v$y", keys: "v$y", regs: regs{v("aa bb\n"), v("aa bb\n")}},

		// More deletes, which the other tests leave the register out of.
		{name: "$X", keys: "$X", text: new("aa b\ncc dd\nee ff\ngg"), regs: regs{v("b"), "", "", "", "", v("b")}},
		{name: "wdiw", content: "aa bb cc", keys: "wdiw", text: new("aa  cc"), regs: regs{v("bb"), "", "", "", "", v("bb")}},
		{name: "di\"", content: `aa "bb" cc`, keys: `di"`, text: new(`aa "" cc`), regs: regs{v("bb"), "", "", "", "", v("bb")}},
		{name: "da(", content: "aa (bb) cc", keys: "da(", text: new("aa  cc"), regs: regs{v("(bb)"), "", "", "", "", v("(bb)")}},
		{name: "di( over lines", content: "f(a\nb)", keys: "f(di(", text: new("f()"), regs: regs{v("a\nb"), "", v("a\nb")}},
		{name: "di( on whole lines", content: "f(\n  x\n  )", keys: "jdi(", text: new("f(\n  )"), regs: regs{V("  x\n"), "", V("  x\n")}},
		// Deleting the only line leaves an empty one, and the line goes
		// below it with p, above it with P, as in Vim.
		{name: "ddp on one line", content: "abc", keys: "ddp", text: new("\nabc"), regs: regs{V("abc\n"), "", V("abc\n")}},
		{name: "ddP on one line", content: "abc", keys: "ddP", text: new("abc\n"), regs: regs{V("abc\n"), "", V("abc\n")}},
		// A visual delete that takes nothing keeps the registers.
		{name: "xvd", content: "a", keys: "xvd", text: new(""), regs: regs{v("a"), "", "", "", "", v("a")}},
		{name: "xvc", content: "a", keys: "xvc<Esc>", text: new(""), regs: regs{v("a"), "", "", "", "", v("a")}},
		{name: "dip", content: "a b\nc d\n\ne", keys: "dip", text: new("\ne"), regs: regs{V("a b\nc d\n"), "", V("a b\nc d\n")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.skip != "" {
				t.Skip(tt.skip)
			}
			start := tt.content
			if start == "" {
				start = registerBuf
			}
			e := newTestEditor(start) // no clipboard
			err := lastKeyErr(t, e, tt.keys)
			if tt.err != nil {
				require.NotNil(t, err)
				assert.Equal(t, ErrFailedToPasteId, err.ID())
				assert.ErrorIs(t, err, tt.err)
			} else {
				assert.Nil(t, err)
			}
			if tt.text != nil {
				assert.Equal(t, *tt.text, content(e), "text")
			}
			assert.Equal(t, tt.regs, registersOf(e), `registers "", "0, "1, "2, "3, "-`)
		})
	}
}

// TestClipboardRegisterMatchesVim checks against Vim 9.2 with +clipboard and
// 'clipboard' set to unnamed: the clipboard is
// the unnamed register, every yank and delete writes it, and p reads it.
func TestClipboardRegisterMatchesVim(t *testing.T) {
	t.Run("text from another app is linewise only if it ends in a line break", func(t *testing.T) {
		for _, tt := range []struct{ clip, text string }{
			{"foo\n", "x\nfoo"},       // V
			{"foo", "xfoo"},           // v
			{"foo\nbar", "xfoo\nbar"}, // v
			{"foo\nbar\n", "x\nfoo\nbar"},
		} {
			cb := &testClipboard{content: tt.clip}
			e := New(cb)
			e.SetContent([]byte("x"))
			assert.Nil(t, lastKeyErr(t, e, "p"))
			assert.Equal(t, tt.text, content(e), "%q", tt.clip)
		}
	})

	t.Run("the core keeps the type of what it wrote itself", func(t *testing.T) {
		cb := &testClipboard{}
		e := New(cb)
		e.SetContent([]byte(registerBuf))
		assert.Nil(t, lastKeyErr(t, e, "v$yjp"))
		assert.Equal(t, []string{"aa bb\n"}, cb.writes)
		assert.Equal(t, "aa bb\ncaa bb\nc dd\nee ff\ngg", content(e), "v$y stays charwise and splits the line")
	})

	t.Run("text copied elsewhere after a core write is typed by its line break", func(t *testing.T) {
		cb := &testClipboard{}
		e := New(cb)
		e.SetContent([]byte(registerBuf))
		assert.Nil(t, lastKeyErr(t, e, "v$y"))
		cb.content = "zz\n" // another app
		assert.Nil(t, lastKeyErr(t, e, "p"))
		assert.Equal(t, "aa bb\nzz\ncc dd\nee ff\ngg", content(e))
	})

	t.Run("a read of other text forgets the type of the core's write", func(t *testing.T) {
		cb := &testClipboard{}
		e := New(cb)
		e.SetContent([]byte("aa bb\ncc"))
		assert.Nil(t, lastKeyErr(t, e, "v$y")) // charwise "aa bb\n"
		cb.content = "x"                       // another app
		assert.Nil(t, lastKeyErr(t, e, "P"))
		cb.content = "aa bb\n" // another app again, now linewise text
		assert.Nil(t, lastKeyErr(t, e, "uGp"))
		assert.Equal(t, "aa bb\ncc\naa bb", content(e))
	})

	t.Run("an empty clipboard puts nothing, with no error", func(t *testing.T) {
		cb := &testClipboard{}
		e := New(cb)
		e.SetContent([]byte(registerBuf))
		assert.Nil(t, lastKeyErr(t, e, "P"))
		assert.Equal(t, registerBuf, content(e))
	})

	t.Run("p reads the clipboard, not the registers", func(t *testing.T) {
		cb := &testClipboard{}
		e := New(cb)
		e.SetContent([]byte(registerBuf))
		assert.Nil(t, lastKeyErr(t, e, "yydw"))
		cb.content = "zz" // copied in another app
		assert.Nil(t, lastKeyErr(t, e, "p"))
		assert.Equal(t, "bzzb\ncc dd\nee ff\ngg", content(e))
	})

	t.Run("ddp and xp put the deleted text back", func(t *testing.T) {
		for _, tt := range []struct{ keys, text string }{
			{"ddp", "cc dd\naa bb\nee ff\ngg"},
			{"xp", "aa bb\ncc dd\nee ff\ngg"},
			{"dwwP", "bb\naa cc dd\nee ff\ngg"},
		} {
			e := New(&testClipboard{})
			e.SetContent([]byte(registerBuf))
			assert.Nil(t, lastKeyErr(t, e, tt.keys), tt.keys)
			assert.Equal(t, tt.text, content(e), tt.keys)
		}
	})

	t.Run("visual p reads the clipboard before it writes the replaced text", func(t *testing.T) {
		cb := &testClipboard{}
		e := New(cb)
		e.SetContent([]byte(registerBuf))
		assert.Nil(t, lastKeyErr(t, e, "yiwwviwp"))
		assert.Equal(t, "aa aa\ncc dd\nee ff\ngg", content(e))
		assert.Equal(t, []string{"aa", "bb"}, cb.writes)
		assert.Equal(t, v("aa"), registersOf(e)[1], `"0 keeps the yank`)
	})

	t.Run("visual P writes nothing", func(t *testing.T) {
		cb := &testClipboard{}
		e := New(cb)
		e.SetContent([]byte(registerBuf))
		assert.Nil(t, lastKeyErr(t, e, "yiwwviwPwviwP"))
		assert.Equal(t, "aa aa\naa dd\nee ff\ngg", content(e))
		assert.Equal(t, []string{"aa"}, cb.writes)
	})
}

// TestDeleteClipboardWriteError checks that a failed clipboard write on a
// delete or a change is sent as an ErrFailedToYank ErrorSignal while the
// edit still happens: the text is deleted, the registers keep it, the
// command ends as it would have, and . and mappings run to their end.
func TestDeleteClipboardWriteError(t *testing.T) {
	// failedWrites types keys, which return no error, and returns how many
	// failed clipboard writes they sent.
	failedWrites := func(t *testing.T, e Editor, keys string) int {
		t.Helper()
		assert.Nil(t, lastKeyErr(t, e, keys))
		errs := errorSignals(e)
		for _, s := range errs {
			id, err := s.Value()
			assert.Equal(t, ErrFailedToYankId, id)
			assert.ErrorIs(t, err, errClipboardWrite)
		}
		return len(errs)
	}

	tests := []struct {
		keys string
		text string
		mode Mode
		reg  string // "" after the keys
	}{
		{"dd", "cc dd\nee ff\ngg", NormalMode, V("aa bb\n")},
		{"x", "a bb\ncc dd\nee ff\ngg", NormalMode, v("a")},
		{"dw", "bb\ncc dd\nee ff\ngg", NormalMode, v("aa ")},
		{"D", "\ncc dd\nee ff\ngg", NormalMode, v("aa bb")},
		{"cw", " bb\ncc dd\nee ff\ngg", InsertMode, v("aa")},
		{"cc", "\ncc dd\nee ff\ngg", InsertMode, V("aa bb\n")},
		{"vld", " bb\ncc dd\nee ff\ngg", NormalMode, v("aa")},
		{"Vd", "cc dd\nee ff\ngg", NormalMode, V("aa bb\n")},
		{"Vc", "\ncc dd\nee ff\ngg", InsertMode, V("aa bb\n")},
		{"dap", "", NormalMode, V("aa bb\ncc dd\nee ff\ngg\n")},
	}
	for _, tt := range tests {
		t.Run(tt.keys, func(t *testing.T) {
			e := New(failWriteClipboard{})
			e.SetContent([]byte(registerBuf))
			assert.Equal(t, 1, failedWrites(t, e, tt.keys))
			assert.Equal(t, tt.text, content(e))
			assert.Equal(t, tt.mode, e.GetState().Mode)
			assert.Empty(t, e.GetState().CommandLine)
			assert.Equal(t, tt.reg, registersOf(e)[0])
		})
	}

	t.Run(". repeats a change with its insert", func(t *testing.T) {
		e := New(failWriteClipboard{})
		e.SetContent([]byte("aa bb cc"))
		failedWrites(t, e, "cwX<Esc>w")
		assert.Equal(t, 1, failedWrites(t, e, "."))
		assert.Equal(t, "X X cc", content(e))
		assert.True(t, e.IsNormalMode())
	})

	t.Run("a mapped change runs to its end", func(t *testing.T) {
		e := New(failWriteClipboard{})
		e.SetContent([]byte("aa bb"))
		require.NoError(t, e.Map(MapNormal, "Q", "cwX<Esc>", true))
		assert.Equal(t, 1, failedWrites(t, e, "Q"))
		assert.Equal(t, "X bb", content(e))
		assert.True(t, e.IsNormalMode())
	})

	t.Run(". repeats the delete", func(t *testing.T) {
		e := New(failWriteClipboard{})
		e.SetContent([]byte(registerBuf))
		assert.Equal(t, 2, failedWrites(t, e, "dd."))
		assert.Equal(t, "ee ff\ngg", content(e))
	})
}

// noDeleteBuffer is a host buffer that refuses every deletion.
type noDeleteBuffer struct{ Buffer }

var errNoDelete = errors.New("read-only")

func (b noDeleteBuffer) DeleteRunesAt(int, int, int) *EditorError {
	return &EditorError{id: ErrInvalidPositionId, err: errNoDelete}
}

// TestFailedDeleteKeepsRegisters checks that a delete or change the buffer
// refuses leaves the registers and the clipboard as they were, and that
// visual p and P put nothing over a selection that is still there.
func TestFailedDeleteKeepsRegisters(t *testing.T) {
	for _, keys := range []string{
		"x", "$X", "dw", "D", "dd", "dj", "cw", "cc", "diw", "dip", "cip", "dap", "cap",
		"vld", "vlc", "Vd", "Vc", "viwp", "viwP", "Vp", "VP",
	} {
		t.Run(keys, func(t *testing.T) {
			cb := &testClipboard{content: "REG"}
			e := New(cb)
			e.SetBuffer(noDeleteBuffer{NewBufferFromBytes([]byte(registerBuf))})
			err := lastKeyErr(t, e, keys)
			require.NotNil(t, err)
			assert.ErrorIs(t, err, errNoDelete)
			assert.Equal(t, registerBuf, content(e))
			assert.Empty(t, cb.writes)
			assert.Equal(t, [6]string{}, registersOf(e))
		})
	}
}

// TestVisualPutRejectedInsert checks that visual p and P report a put the
// buffer refuses as ErrFailedToPaste, as a host's own Editor does.
func TestVisualPutRejectedInsert(t *testing.T) {
	for _, keys := range []string{"yiwwviwp", "yiwwviwP", "yyjVp", "yyjVP"} {
		t.Run(keys, func(t *testing.T) {
			e := New(nil)
			e.SetBuffer(failingInsertBuffer{NewBufferFromBytes([]byte(registerBuf))})
			err := lastKeyErr(t, e, keys)
			require.NotNil(t, err)
			assert.Equal(t, ErrFailedToPasteId, err.ID())
			assert.ErrorIs(t, err, errInsertFailed)
		})
	}
}

// publicPasteEditor is the core editor seen only through the public Editor
// interface, as a host's own Editor wrapping it would be.
type publicPasteEditor struct{ Editor }

// TestVisualPutPublicFallback checks visual p and P on an Editor that isn't
// the core one: the selection is replaced by one copy of what its
// PasteBefore puts.
func TestVisualPutPublicFallback(t *testing.T) {
	for _, tt := range []struct {
		name string
		mode EditorMode
		want string
	}{
		{"v", NewVisualMode(), "aa b\na\nbb\ncc"}, // linewise, so above the line, as PasteBefore puts it
		{"V", NewVisualLineMode(), "aa b\nbb\ncc"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			core := New(&testClipboard{content: "aa b\n"})
			core.SetContent([]byte("aa\nbb\ncc"))
			host := publicPasteEditor{core}
			buffer := core.GetBuffer()
			tt.mode.Enter(host, buffer)
			require.Nil(t, tt.mode.HandleKey(host, buffer, KeyEvent{Rune: 'p'}))
			assert.Equal(t, tt.want, content(core))
		})
	}
}
