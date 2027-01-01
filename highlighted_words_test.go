package goeditor

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/rivo/uniseg"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func highlightedWordsModel() Model {
	m := New(80, 24)
	m.SetHighlightedWords(map[string]lipgloss.Style{
		"SELECT":          lipgloss.NewStyle().Bold(true),
		"SELECT DISTINCT": lipgloss.NewStyle().Italic(true),
		"FROM":            lipgloss.NewStyle().Underline(true),
		"WHERE":           lipgloss.NewStyle().Bold(true),
		"JOIN":            lipgloss.NewStyle().Bold(true),
		"":                lipgloss.NewStyle().Bold(true),
	})
	return m
}

func TestHighlightedWordMatch(t *testing.T) {
	m := highlightedWordsModel()
	tests := []struct {
		name string
		text string
		at   int
		want int
	}{
		{"word", "SELECT a", 0, len("SELECT")},
		{"longest word wins", "SELECT DISTINCT a", 0, len("SELECT DISTINCT")},
		{"after a space", "a FROM b", 2, len("FROM")},
		{"inside a longer word", "xFROM", 1, 0},
		{"followed by a letter", "FROMx", 0, 0},
		{"no match", "nothing", 0, 0},
		{"empty word never matches", "", 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := m.findHighlightedWordMatch([]rune(tt.text), tt.at)
			assert.Equal(t, tt.want, got.length)
		})
	}
}

// The words were compiled again whenever a hash taken in map order, which Go
// randomises, came out different: with two words or more, on most lookups.
func TestHighlightedWordMatchDoesNotAllocate(t *testing.T) {
	m := highlightedWordsModel()
	line := []rune("SELECT a FROM b WHERE c")
	allocs := testing.AllocsPerRun(100, func() {
		for i := range line {
			m.findHighlightedWordMatch(line, i)
		}
	})
	require.Zero(t, allocs)
}

func TestSetHighlightedWordsReplacesTheWords(t *testing.T) {
	m := highlightedWordsModel()
	m.SetHighlightedWords(map[string]lipgloss.Style{"UPDATE": lipgloss.NewStyle()})
	assert.Zero(t, m.findHighlightedWordMatch([]rune("SELECT"), 0).length)
	assert.Equal(t, len("UPDATE"), m.findHighlightedWordMatch([]rune("UPDATE"), 0).length)

	m.SetHighlightedWords(nil)
	assert.Zero(t, m.findHighlightedWordMatch([]rune("UPDATE"), 0).length)
}

// TestSearchMatchOverHighlightedWord checks that a search match is drawn in
// SearchHighlightStyle on a highlighted word, on the matched characters only,
// and that the rest of the word keeps its own style.
func TestSearchMatchOverHighlightedWord(t *testing.T) {
	red := lipgloss.NewStyle().Foreground(lipgloss.Color("#ff0000"))

	tests := []struct {
		name   string
		search string
		keys   string // typed after the search; leaves the cursor on the second row
		want   string // the style of each character of "func a": s(earch), w(ord), v(isual), or - for none
	}{
		{name: "whole word", search: "func", keys: "G", want: "ssss--"},
		{name: "start of the word", search: "fu", keys: "G", want: "ssww--"},
		{name: "middle of the word", search: "un", keys: "G", want: "wssw--"},
		{name: "past the end of the word", search: "nc a", keys: "G", want: "wwssss"},
		{name: "no match on the word", search: "a", keys: "G", want: "wwww-s"},
		{name: "inside a selection", search: "un", keys: "ggVj", want: "vssv--"},
	}

	for _, tt := range tests {
		for _, syntax := range []bool{false, true} {
			name := tt.name + "/plain"
			if syntax {
				name = tt.name + "/syntax"
			}

			t.Run(name, func(t *testing.T) {
				m, _ := newCursorTestModel(20, 6, false, syntax)
				m.SetHighlightedWords(map[string]lipgloss.Style{"func": red})
				m.SetContent("func a\n-")
				// From the second row every search wraps to the first.
				require.NoError(t, m.SetCursorPosition(1, 0))
				m = typeText("/" + tt.search)(m)
				m = pressSpecial(tea.KeyEnter)(m)
				m = typeText(tt.keys)(m)
				require.Equal(t, 1, m.GetCursorPosition().Row)

				row := strings.Split(m.viewport.GetContent(), "\n")[0]
				require.Equal(t, "func a", strings.TrimRight(ansi.Strip(row), " "))

				styles := map[rune]lipgloss.Style{
					's': m.theme.SearchHighlightStyle,
					'w': red,
					'v': m.theme.SelectionStyle.Inherit(red),
				}
				for i, kind := range tt.want {
					style, ok := styles[kind]
					if !ok {
						continue // not part of the word or a match
					}

					got := ansi.Cut(row, i, i+1)
					want := style.Render("func a"[i : i+1])
					assert.Containsf(t, got, want, "character %d", i)
				}
			})
		}
	}
}

// TestSearchMatchInsideGrapheme checks that a search match on any part of a
// character of several runes styles the whole character, as Vim does for a
// combining mark, on a highlighted word and on plain text.
func TestSearchMatchInsideGrapheme(t *testing.T) {
	for _, tt := range []struct {
		name   string
		text   string
		search string
		want   string // the character drawn in SearchHighlightStyle
	}{
		{"start of a zwj sequence", "👩\u200d💻", "👩", "👩\u200d💻"},
		{"end of a zwj sequence", "👩\u200d💻", "💻", "👩\u200d💻"},
		{"combining mark", "cafe\u0301", "\u0301", "e\u0301"},
	} {
		for _, word := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/word=%t", tt.name, word), func(t *testing.T) {
				m, _ := newCursorTestModel(20, 6, false, false)
				if word {
					m.SetHighlightedWords(map[string]lipgloss.Style{tt.text: lipgloss.NewStyle().Bold(true)})
				}
				m.SetContent(tt.text + " x\n-")
				require.NoError(t, m.SetCursorPosition(1, 0))
				m = typeText("/" + tt.search)(m)
				m = pressSpecial(tea.KeyEnter)(m)
				m = typeText("G")(m)

				row := strings.Split(m.viewport.GetContent(), "\n")[0]
				assert.Equal(t, tt.text+" x", strings.TrimRight(ansi.Strip(row), " "))
				assert.Contains(t, row, m.theme.SearchHighlightStyle.Render(tt.want))
				assert.Equal(t, 1, strings.Count(row, sgrFg(m.theme.SearchHighlightStyle.GetForeground())), "characters in the search style")
			})
		}
	}
}

// TestHighlightedWordGraphemeWidth checks that a highlighted word is drawn by
// grapheme, as wide as the layout makes it, so the row fits the viewport and
// the cursor after the word is drawn.
func TestHighlightedWordGraphemeWidth(t *testing.T) {
	for _, tt := range []struct {
		name string
		word string
	}{
		{"zwj sequence", "👩\u200d💻"},
		{"skin tone", "👍🏽"},
		{"flag", "🇷🇴"},
		{"variation selector", "❤\ufe0f"},
		{"combining mark", "cafe\u0301"},
		{"several graphemes", "a👩\u200d💻🇷🇴"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			m, _ := newCursorTestModel(20, 6, false, false)
			style := lipgloss.NewStyle().Bold(true)
			m.SetHighlightedWords(map[string]lipgloss.Style{tt.word: style})
			m.SetContent(tt.word + " x")
			require.NoError(t, m.SetCursorPosition(0, len([]rune(tt.word))+1))

			_, col, rows := drawnCursor(t, m)
			assert.Equal(t, getVisualWidth(tt.word)+1, col)
			assert.Equal(t, tt.word+" x", strings.TrimRight(ansi.Strip(rows[0]), " "))
			assert.Equal(t, 20, ansi.StringWidth(rows[0]))

			// Every grapheme is drawn whole, in the word's style.
			style = style.Background(m.theme.CurrentLineStyle.GetBackground())
			for gr := uniseg.NewGraphemes(tt.word); gr.Next(); {
				assert.Contains(t, rows[0], style.Render(gr.Str()))
			}
		})
	}
}

// BenchmarkRenderHighlightedWords measures a redraw of a screen of SQL with
// highlighted keywords.
func BenchmarkRenderHighlightedWords(b *testing.B) {
	m := highlightedWordsModel()
	m.Focus()
	m.SetContent(strings.Repeat("SELECT a, b FROM table_name JOIN other ON x WHERE c = 1\n", 200))
	b.ResetTimer()
	for b.Loop() {
		m.renderVisibleSlice()
	}
}
