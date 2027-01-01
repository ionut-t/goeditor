package goeditor

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/ionut-t/goeditor/highlighter"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestSelectionStyleLayersOverText checks that everything SelectionStyle and
// HighlightYankStyle set is drawn, not only their background, and that what
// they leave unset comes from the text underneath, with or without a syntax
// highlighter and on highlighted words.
func TestSelectionStyleLayersOverText(t *testing.T) {
	theme := DefaultTheme(true)
	reverse := lipgloss.NewStyle().Reverse(true)
	red := lipgloss.Color("#ff0000")
	currentLine := theme.CurrentLineStyle.GetBackground()

	hl := highlighter.New("go", "monokai")
	hl.Tokenise([]string{"func a"}, 0, 1)
	token, ok := highlighter.FindTokenAtPosition(hl.GetTokenPositionsForLine(0), 0)
	require.True(t, ok)
	keyword := hl.GetStyleForToken(token.Type).GetForeground()

	tests := []struct {
		name      string
		selection lipgloss.Style
		syntax    bool
		word      bool
		keys      string
		row       int // row whose first character is checked
		want      lipgloss.Style
	}{
		{name: "reverse selection", selection: reverse, keys: "vj", want: reverse},
		{name: "reverse selection over syntax", selection: reverse, syntax: true, keys: "vj", want: reverse.Foreground(keyword)},
		{name: "reverse selection over a word", selection: reverse, word: true, keys: "vj", want: reverse.Foreground(red)},
		{name: "reverse selection on the cursor line", selection: reverse, keys: "vl", want: reverse.Background(currentLine)},
		{name: "background selection over syntax", selection: theme.SelectionStyle, syntax: true, keys: "vj", want: theme.SelectionStyle.Foreground(keyword)},
		{name: "yank", selection: theme.SelectionStyle, keys: "yj", row: 1, want: theme.HighlightYankStyle},
		{name: "yank over syntax", selection: theme.SelectionStyle, syntax: true, keys: "yj", row: 1, want: theme.HighlightYankStyle},
		{name: "yank over a word", selection: theme.SelectionStyle, word: true, keys: "yj", row: 1, want: theme.HighlightYankStyle},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := New(20, 6, WithClipboard(&memClipboard{}))
			testTheme := theme
			testTheme.SelectionStyle = tt.selection
			m.WithTheme(testTheme)
			m.HideLineNumbers(true)
			if tt.syntax {
				m.WithSyntaxHighlighter(highlighter.New("go", "monokai"))
			}
			if tt.word {
				m.SetHighlightedWords(map[string]lipgloss.Style{"func": lipgloss.NewStyle().Foreground(red)})
			}
			m.Focus()
			m.SetContent("func a\nfunc b")
			m = typeText(tt.keys)(m)

			row := strings.Split(m.viewport.GetContent(), "\n")[tt.row]
			require.True(t, strings.HasPrefix(ansi.Strip(row), "func"))

			// The escape sequence before the first character is its style.
			got, _, _ := strings.Cut(row, "f")
			want, _, _ := strings.Cut(tt.want.Render("f"), "f")
			assert.Equal(t, want, got)
		})
	}
}
