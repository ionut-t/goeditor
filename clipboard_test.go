package goeditor

import (
	"testing"

	"github.com/ionut-t/goeditor/core"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestWithClipboardNil checks that WithClipboard(nil) keeps the register in
// the editor: yank and put work, and p with nothing yanked or deleted yet is
// Vim's E353.
func TestWithClipboardNil(t *testing.T) {
	newModel := func() Model {
		m := New(40, 10, WithClipboard(nil))
		m.Focus()
		m.SetContent("hello\nworld")
		return m
	}
	handle := func(e core.Editor, keys string) *core.EditorError {
		var err *core.EditorError
		for _, r := range keys {
			err = e.HandleKey(core.KeyEvent{Rune: r})
		}
		return err
	}

	for _, keys := range []string{"p", "P", "$vp", "Vp"} {
		t.Run(keys+" with nothing to put", func(t *testing.T) {
			m := newModel()
			err := handle(m.GetEditor(), keys)
			require.NotNil(t, err)
			assert.Equal(t, core.ErrFailedToPasteId, err.ID())
			assert.ErrorIs(t, err, core.ErrNothingInRegister)
		})
	}

	for _, tt := range []struct{ keys, text string }{
		{"yyp", "hello\nhello\nworld"},
		{"ddp", "world\nhello"},
		{"xp", "ehllo\nworld"},
		{"v$yjp", "hello\nwhello\norld"},
	} {
		t.Run(tt.keys, func(t *testing.T) {
			m := newModel()
			require.Nil(t, handle(m.GetEditor(), tt.keys))
			assert.Equal(t, tt.text, m.GetEditor().GetBuffer().GetCurrentContent())
		})
	}

	t.Run("through the model", func(t *testing.T) {
		assert.NotPanics(t, func() { typeText("yyp$vpVp")(newModel()) })
	})
}
