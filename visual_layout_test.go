package goeditor

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/ionut-t/goeditor/core"
	"github.com/ionut-t/goeditor/highlighter"
	"github.com/rivo/uniseg"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// Action helpers for driving the Model the same way a real terminal frontend
// would: through Update with bubbletea key messages.
// ---------------------------------------------------------------------------

type modelAction func(Model) Model

func typeRune(r rune) modelAction {
	return func(m Model) Model {
		m, _ = m.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
		return m
	}
}

func typeText(s string) modelAction {
	return func(m Model) Model {
		for _, r := range s {
			m = typeRune(r)(m)
		}
		return m
	}
}

func pressSpecial(code rune) modelAction {
	return func(m Model) Model {
		m, _ = m.Update(tea.KeyPressMsg{Code: code})
		return m
	}
}

func resizeTo(w, h int) modelAction {
	return func(m Model) Model {
		m.SetSize(w, h)
		return m
	}
}

var escKey = pressSpecial(tea.KeyEscape)

// ---------------------------------------------------------------------------
// The core regression guard: whatever is visible in the internal visual
// layout for the current viewport must actually show up, verbatim, in the
// rendered (ANSI-stripped) content. This is the property that fails when
// "the line with the cursor disappears" — the layout says the text is there,
// but the render for that row comes out blank or truncated.
// ---------------------------------------------------------------------------

// expandTabsForCompare mirrors the tab-stop math renderSegment uses (tab
// width 4, measured from the start of the segment) so expected content can
// be compared against the rendered, tab-expanded row text.
func expandTabsForCompare(s string) string {
	const tabWidth = 4
	var b strings.Builder
	col := 0
	for _, r := range s {
		if r == '\t' {
			spaces := tabWidth - (col % tabWidth)
			b.WriteString(strings.Repeat(" ", spaces))
			col += spaces
		} else {
			b.WriteRune(r)
			col++
		}
	}
	return b.String()
}

func assertVisibleContentIntact(t *testing.T, m Model, label string) {
	t.Helper()

	stripped := ansi.Strip(m.viewport.View())
	rows := strings.Split(stripped, "\n")

	height := m.viewport.Height()
	for i := range height {
		absRow := m.currentVisualTopLine + i
		if m.fullVisualLayoutHeight == 0 || absRow >= m.fullVisualLayoutHeight {
			continue
		}

		cacheIdx := absRow - m.visualLayoutCacheStartVisualRow
		if cacheIdx < 0 || cacheIdx >= len(m.visualLayoutCache) {
			// Row falls outside the currently cached window (can happen with
			// the lazy layout); nothing to check against.
			continue
		}

		vli := m.visualLayoutCache[cacheIdx]
		expected := strings.TrimRight(expandTabsForCompare(vli.Content), " ")
		if expected == "" {
			continue
		}

		require.Lessf(t, i, len(rows), "%s: row %d (logical line %d, %q) missing entirely from rendered output", label, i, vli.LogicalRow, expected)
		assert.Containsf(t, rows[i], expected, "%s: row %d (logical line %d) should render %q", label, i, vli.LogicalRow, expected)
	}
}

// runScenario replays every action, asserting after each one that the
// visible content matches the internal layout. It also asserts that the
// cursor's own logical row is always represented within the rendered slice
// so a bug can't hide a whole row by pointing the cursor off-screen.
func runScenario(t *testing.T, m Model, actions []modelAction) Model {
	t.Helper()

	assertVisibleContentIntact(t, m, "initial")

	for i, act := range actions {
		m = act(m)
		label := fmt.Sprintf("step %d", i)
		assertVisibleContentIntact(t, m, label)

		cursorRow := m.editor.GetBuffer().GetCursor().Position.Row
		if m.fullVisualLayoutHeight > 0 {
			found := false
			for _, vli := range m.visualLayoutCache {
				if vli.LogicalRow == cursorRow {
					found = true
					break
				}
			}
			// The cursor's logical row should be represented somewhere in the
			// cached layout window; if it isn't, the cache failed to track the
			// cursor and rendering can silently show stale/blank content.
			assert.Truef(t, found, "%s: cursor row %d not present in visual layout cache", label, cursorRow)
		}
	}

	return m
}

// ---------------------------------------------------------------------------
// Scenarios
// ---------------------------------------------------------------------------

func TestRenderedContentNeverDropsCharacters(t *testing.T) {
	longWrappingComment := "\t// this is a fairly long comment line that should wrap across multiple visual rows in a narrow viewport"

	scenarios := []struct {
		name        string
		content     string
		width       int
		height      int
		highlighted bool
		actions     []modelAction
	}{
		{
			name:    "short lines, plain navigation",
			content: "hello\nworld\nfoo bar baz\nqux\n",
			width:   40, height: 10,
			actions: []modelAction{
				typeRune('j'), typeRune('j'), typeRune('j'),
				typeRune('k'), typeRune('k'),
				typeRune('l'), typeRune('l'), typeRune('h'),
			},
		},
		{
			name:    "long wrapped line, narrow tall viewport",
			content: "package main\n\nimport \"fmt\"\n\nfunc main() {\n" + longWrappingComment + "\n\tx := 1\n\ty := 2\n\tfmt.Println(x + y)\n}\n",
			width:   30, height: 12,
			actions: []modelAction{
				typeRune('j'), typeRune('j'), typeRune('j'), typeRune('j'), typeRune('j'),
				typeRune('j'), typeRune('j'), typeRune('j'),
				typeRune('k'), typeRune('k'), typeRune('k'), typeRune('k'),
			},
		},
		{
			name:    "long wrapped line, tiny viewport (segment doesn't fully fit)",
			content: "package main\n\nimport \"fmt\"\n\nfunc main() {\n" + longWrappingComment + "\n\tx := 1\n\ty := 2\n\tfmt.Println(x + y)\n}\n",
			width:   30, height: 8,
			actions: []modelAction{
				typeRune('j'), typeRune('j'), typeRune('j'), typeRune('j'), typeRune('j'),
				typeRune('j'), typeRune('j'), typeRune('j'),
				typeRune('k'), typeRune('k'), typeRune('k'), typeRune('k'), typeRune('k'), typeRune('k'), typeRune('k'), typeRune('k'),
			},
		},
		{
			name:    "long wrapped line with syntax highlighter",
			content: "package main\n\nimport \"fmt\"\n\nfunc main() {\n" + longWrappingComment + "\n\tx := 1\n\ty := 2\n\tfmt.Println(x + y)\n}\n",
			width:   30, height: 10,
			highlighted: true,
			actions: []modelAction{
				typeRune('j'), typeRune('j'), typeRune('j'), typeRune('j'), typeRune('j'),
				typeRune('j'), typeRune('j'), typeRune('j'),
				typeRune('k'), typeRune('k'), typeRune('k'), typeRune('k'),
			},
		},
		{
			name:    "typing reflows the current line while wrapping",
			content: "package main\n\nfunc main() {\n\t// short\n}\n",
			width:   30, height: 10,
			actions: []modelAction{
				typeRune('j'), typeRune('j'), typeRune('j'),
				typeRune('$'), typeRune('a'),
				typeText(" this is extra text that should push the comment line well past the wrap width"),
				escKey,
			},
		},
		{
			name:    "typing then backspacing unwraps the current line",
			content: "package main\n\nfunc main() {\n\t// short\n}\n",
			width:   30, height: 10,
			actions: []modelAction{
				typeRune('j'), typeRune('j'), typeRune('j'),
				typeRune('$'), typeRune('a'),
				typeText(" this is extra text that should push the comment line well past the wrap width"),
				pressSpecial(tea.KeyBackspace), pressSpecial(tea.KeyBackspace), pressSpecial(tea.KeyBackspace),
				pressSpecial(tea.KeyBackspace), pressSpecial(tea.KeyBackspace), pressSpecial(tea.KeyBackspace),
				pressSpecial(tea.KeyBackspace), pressSpecial(tea.KeyBackspace), pressSpecial(tea.KeyBackspace),
				pressSpecial(tea.KeyBackspace), pressSpecial(tea.KeyBackspace), pressSpecial(tea.KeyBackspace),
				pressSpecial(tea.KeyBackspace), pressSpecial(tea.KeyBackspace), pressSpecial(tea.KeyBackspace),
				escKey,
			},
		},
		{
			name:    "resize while cursor sits on a wrapped line",
			content: "package main\n\nfunc main() {\n" + longWrappingComment + "\n}\n",
			width:   40, height: 12,
			actions: []modelAction{
				typeRune('j'), typeRune('j'), typeRune('j'),
				resizeTo(20, 8),
				resizeTo(60, 20),
				resizeTo(15, 6),
			},
		},
		{
			name:    "undo/redo around an edit on a wrapped line",
			content: "package main\n\nfunc main() {\n" + longWrappingComment + "\n}\n",
			width:   30, height: 10,
			actions: []modelAction{
				typeRune('j'), typeRune('j'), typeRune('j'),
				typeRune('$'), typeRune('a'),
				typeText(" more text to force a rewrap here"),
				escKey,
				typeRune('u'), typeRune('u'), typeRune('u'),
				pressSpecial(tea.KeyEscape),
			},
		},
		{
			name:    "visual selection over a wrapped line",
			content: "package main\n\nfunc main() {\n" + longWrappingComment + "\n}\n",
			width:   30, height: 10,
			actions: []modelAction{
				typeRune('j'), typeRune('j'), typeRune('j'),
				typeRune('0'), typeRune('v'),
				typeRune('$'),
				escKey,
				typeRune('V'),
				typeRune('j'),
				escKey,
			},
		},
		{
			name:    "search highlighting active on a wrapped line",
			content: "package main\n\nfunc main() {\n" + longWrappingComment + "\n\tvisual := true\n}\n",
			width:   30, height: 10,
			actions: []modelAction{
				typeRune('/'), typeText("visual"), pressSpecial(tea.KeyEnter),
				typeRune('n'),
				escKey,
			},
		},
	}

	for _, sc := range scenarios {
		t.Run(sc.name, func(t *testing.T) {
			m := New(sc.width, sc.height)
			if sc.highlighted {
				m.WithSyntaxHighlighter(highlighter.New("go", "monokai"))
			}
			m.Focus()
			m.SetContent(sc.content)

			runScenario(t, m, sc.actions)
		})
	}
}

// TestContentVisibleWithoutAnyUpdateCall is a regression test for a bug
// where the viewport's rendered content was only ever populated from inside
// Update() on a tea.KeyMsg. Any state-changing call made outside that path —
// including the very first paint of a freshly loaded buffer, before the user
// has pressed a single key — left View() showing blank/stale content until
// the next keystroke happened to trigger a redraw. This is the mechanism
// behind "the current line disappears until the cursor changes line".
func TestContentVisibleWithoutAnyUpdateCall(t *testing.T) {
	m := New(40, 10)
	m.Focus()
	m.SetContent("alpha\nbeta\ngamma\ndelta\n")

	stripped := ansi.Strip(m.View())
	assert.Contains(t, stripped, "alpha")
	assert.Contains(t, stripped, "beta")
	assert.Contains(t, stripped, "gamma")
	assert.Contains(t, stripped, "delta")
}

// TestSetCursorPositionRendersWithoutKeypress covers the same stale-render
// bug for a programmatic cursor jump (e.g. restoring a saved position, or
// "go to line" triggered by something other than a key event): the new
// cursor row must be visible, and the viewport must have scrolled to show
// it, without any Update() call in between.
func TestSetCursorPositionRendersWithoutKeypress(t *testing.T) {
	var b strings.Builder
	for i := 1; i <= 50; i++ {
		fmt.Fprintf(&b, "line number %d\n", i)
	}

	m := New(40, 10)
	m.Focus()
	m.SetContent(b.String())

	require.NoError(t, m.SetCursorPosition(40, 0))

	stripped := ansi.Strip(m.View())
	assert.Containsf(t, stripped, "line number 41", "expected the jumped-to line to be visible: %s", stripped)
}

// TestSetSizeRendersWithoutKeypress covers a resize (e.g. a terminal resize
// event delivered as something other than a focused key press) reflecting
// immediately in View().
func TestSetSizeRendersWithoutKeypress(t *testing.T) {
	m := New(80, 20)
	m.Focus()
	m.SetContent("alpha\nbeta\ngamma\n")

	m.SetSize(20, 6)

	stripped := ansi.Strip(m.View())
	assert.Contains(t, stripped, "alpha")
	assert.Contains(t, stripped, "beta")
	assert.Contains(t, stripped, "gamma")
}

// TestScrollingLargeFileKeepsAllLinesReachable drives the model through a
// buffer large enough to trigger the lazy visual-layout path (> 100 lines)
// and checks the content-integrity property while scrolling down and back up
// through the whole file, and while jumping around with G/gg.
func TestScrollingLargeFileKeepsAllLinesReachable(t *testing.T) {
	var b strings.Builder
	for i := 1; i <= 250; i++ {
		fmt.Fprintf(&b, "line number %d with a bit of filler text so it is not trivially short\n", i)
	}

	m := New(40, 15)
	m.WithSyntaxHighlighter(highlighter.New("go", "monokai"))
	m.Focus()
	m.SetContent(b.String())

	var actions []modelAction
	for range 260 {
		actions = append(actions, typeRune('j'))
	}
	for range 260 {
		actions = append(actions, typeRune('k'))
	}
	actions = append(actions,
		typeRune('G'),
		typeRune('g'), typeRune('g'),
		typeRune('G'),
	)

	runScenario(t, m, actions)
}

// TestViewIsIdempotentAcrossRepeatedRenders guards against the class of bug
// where re-rendering unchanged state (e.g. from a blink tick with no other
// change) produces a different frame than the first render — a real
// terminal's diff-based repaint can then decide there's nothing to redraw and
// leave stale (blank) content on screen.
func TestViewIsIdempotentAcrossRepeatedRenders(t *testing.T) {
	m := New(30, 12)
	m.WithSyntaxHighlighter(highlighter.New("go", "monokai"))
	m.Focus()
	m.SetContent("package main\n\nfunc main() {\n\t// this is a fairly long comment that should wrap in a narrow viewport\n\tx := 1\n}\n")

	m, _ = m.Update(tea.KeyPressMsg{Code: 'j'})
	m, _ = m.Update(tea.KeyPressMsg{Code: 'j'})
	m, _ = m.Update(tea.KeyPressMsg{Code: 'j'})

	first := m.View()
	for i := range 5 {
		next := m.View()
		assert.Equalf(t, first, next, "View() output changed on repeated call %d with no state change", i)
	}
}

func TestWrapLine(t *testing.T) {
	tests := []struct {
		name  string
		line  string
		width int
		want  []string
	}{
		{"empty", "", 10, []string{""}},
		{"fits exactly", "hello", 5, []string{"hello"}},
		{"fits under", "hi", 10, []string{"hi"}},
		{"keeps the space at a full row", "hello world", 5, []string{"hello", " ", "world"}},
		{"breaks after the space", "abcdefgh ijkl", 10, []string{"abcdefgh ", "ijkl"}},
		{"breaks after a tab", "abcdef\tghij", 8, []string{"abcdef\t", "ghij"}},
		{"hard break, no spaces", "abcdefghij", 4, []string{"abcd", "efgh", "ij"}},
		{"zero width returns whole line", "hello world", 0, []string{"hello world"}},
		{"negative width returns whole line", "hello world", -1, []string{"hello world"}},
		{"single grapheme wider than width still makes progress", "a", 0, []string{"a"}},
		{"keeps a run of spaces at a wrap", "aaaaa   bbbbb", 5, []string{"aaaaa", "   ", "bbbbb"}},
		{"spaces longer than the row continue on the next rows", "ab" + strings.Repeat(" ", 20) + "cd", 10, []string{"ab        ", "          ", "  cd"}},
		{"spaces only", strings.Repeat(" ", 25), 10, []string{"          ", "          ", "     "}},
		{"more runes than cells but fits", "a\u0334\u0335b\u0334 c\u0334\u0335\u0336", 4, []string{"a\u0334\u0335b\u0334 c\u0334\u0335\u0336"}},
		{"more runes than cells, wraps after the space", "a\u0334\u0335b\u0334 c\u0334\u0335\u0336d", 4, []string{"a\u0334\u0335b\u0334 ", "c\u0334\u0335\u0336d"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := wrapLine(tt.line, tt.width)
			assert.Equal(t, tt.want, got)
		})
	}
}

// TestLineRowsMatchesWrapLine guards the ASCII fast path: it has to agree with
// wrapLine, which is what the layout actually draws.
func TestLineRowsMatchesWrapLine(t *testing.T) {
	lines := []string{
		"",
		"short",
		strings.Repeat("x", 20),
		strings.Repeat("x", 21),
		"words that wrap at a space somewhere in the middle",
		"\tindented with a tab",
		"emoji 👍🏽 and wide 漢字 characters",
		"trailing space ",
		"~ and ' ' are the ends of printable ASCII",
	}
	for _, line := range lines {
		for _, width := range []int{0, 1, 5, 20, 21, 80} {
			assert.Equalf(t, len(wrapLine(line, width)), lineRows([]rune(line), width), "%q at width %d", line, width)
		}
	}
}

// TestWrapLineNeverDropsRunes checks that the segments put back together are
// the line: nothing, not even a blank at a wrap point, is dropped.
func TestWrapLineNeverDropsRunes(t *testing.T) {
	inputs := []string{
		"the quick brown fox jumps over the lazy dog",
		"supercalifragilisticexpialidocious",
		"a b c d e f g h i j k l m n o p",
		"👍🏽 emoji flag 🇷🇴 and text mixed together for width edge cases",
		"aaaa bbbb\tcccc dddd",
		"\tleading\ttabs\t\tand  double  spaces\t",
		strings.Repeat(" ", 25),
		"ab" + strings.Repeat(" ", 20) + "cd",
	}

	for _, in := range inputs {
		for width := 1; width <= 20; width++ {
			segs := wrapLine(in, width)
			require.Equalf(t, in, strings.Join(segs, ""), "input %q at width %d: segments=%q", in, width, segs)
		}
	}
}

func TestVisualLayoutSegmentsMatchBuffer(t *testing.T) {
	inputs := []string{
		"aaaa bbbb\tcccc dddd",
		"\tleading\ttabs\t\tand  double  spaces\t",
		"the quick brown fox jumps over the lazy dog",
		"👍🏽 emoji flag 🇷🇴 and\ttabs 漢字 mixed together for width edge cases",
		"trailing spaces   ",
		strings.Repeat(" ", 25),
		"ab" + strings.Repeat(" ", 20) + "cd",
	}

	m := New(80, 20)
	for _, in := range inputs {
		runes := []rune(in)
		for width := 1; width <= 20; width++ {
			var layout []VisualLineInfo
			m.appendVisualLayoutForLine(0, in, width, &layout)
			end := 0
			for i, vli := range layout {
				require.Equalf(t, end, vli.LogicalStartCol, "input %q at width %d segment %d doesn't start where the previous one ended", in, width, i)
				content := []rune(vli.Content)
				end = vli.LogicalStartCol + len(content)
				require.LessOrEqualf(t, end, len(runes), "input %q at width %d segment %d overruns the line", in, width, i)
				require.Equalf(t, string(runes[vli.LogicalStartCol:end]), vli.Content,
					"input %q at width %d segment %d: content does not match buffer at LogicalStartCol=%d", in, width, i, vli.LogicalStartCol)
			}
			require.Equalf(t, len(runes), end, "input %q at width %d: segments stop before the end of the line", in, width)
		}
	}
}

func TestNextGraphemeMatchesFullScan(t *testing.T) {
	// fullScan is the previous nextGrapheme: it hands uniseg the whole rest of
	// the line, so it is correct by construction but quadratic over a line.
	fullScan := func(runes []rune, startIdx, currentCol int) (string, int, int) {
		gr := uniseg.NewGraphemes(string(runes[startIdx:]))
		gr.Next()
		s := gr.Str()
		if s == "\t" {
			return s, 4 - currentCol%4, 1
		}
		return s, uniseg.StringWidth(s), len([]rune(s))
	}

	inputs := []string{
		"plain ascii, with punctuation ~!",
		"tabs\tin\t\tthe middle\t",
		"e\u0301 combining after ascii, a\u0308\u0301 twice",
		"e" + strings.Repeat("\u0301", 40) + " longer than the window",
		strings.Repeat("\u0301", 20) + " leading combining marks",
		"👍🏽 skin tone, 🇷🇴🇬🇧 flags, 👨‍👩‍👧‍👦 family",
		strings.Repeat("👨‍👩‍👧‍👦", 6),
		"wide 漢字 and 한국어 and jamo \u1100\u1161\u11a8",
		"crlf\r\nand control \x01\x7f chars",
		"\t\u0301 tab then combining",
		"ends with combining e\u0301",
	}

	for _, in := range inputs {
		runes := []rune(in)
		for start := range runes {
			for _, col := range []int{0, 1, 3, 4, 7} {
				wantStr, wantWidth, wantN := fullScan(runes, start, col)
				gotStr, gotWidth, gotN := nextGrapheme(runes, start, col)
				require.Equalf(t, wantStr, gotStr, "input %q start %d col %d: grapheme", in, start, col)
				require.Equalf(t, wantWidth, gotWidth, "input %q start %d col %d: width", in, start, col)
				require.Equalf(t, wantN, gotN, "input %q start %d col %d: runes consumed", in, start, col)
			}
		}
	}

	for r := rune(' '); r <= '~'; r++ {
		str, width, n := nextGrapheme([]rune{r, 'x'}, 0, 0)
		require.Equalf(t, string(r), str, "printable ASCII %q", r)
		require.Equal(t, 1, width)
		require.Equal(t, 1, n)
	}

	str, width, n := nextGrapheme([]rune("abc"), 3, 0)
	assert.Equal(t, "", str)
	assert.Equal(t, 0, width)
	assert.Equal(t, 0, n)
}

// nextGrapheme returns printable ASCII without asking uniseg when the next rune
// is ASCII too. That relies on no ASCII rune joining a printable ASCII rune into
// a larger grapheme; this checks it against uniseg for every such pair.
func TestPrintableASCIINeverJoinsWithASCII(t *testing.T) {
	for a := rune(' '); a <= '~'; a++ {
		for b := range rune(utf8.RuneSelf) {
			cluster, _, _, _ := uniseg.FirstGraphemeClusterInString(string([]rune{a, b}), -1)
			require.Equalf(t, string(a), cluster, "%q followed by %q forms one grapheme", a, b)
		}
	}
}

func TestGetVisualWidth(t *testing.T) {
	assert.Equal(t, 0, getVisualWidth(""))
	assert.Equal(t, 5, getVisualWidth("hello"))
	assert.Equal(t, 4, getVisualWidthAt("\t", 0))
	assert.Equal(t, 1, getVisualWidthAt("\t", 3))
	assert.Equal(t, 4, getVisualWidthAt("\t", 4))
}

// TestCursorInsideGrapheme checks that the cursor on any rune of a character
// made of several, which is drawn as one, is drawn on that character and not
// on what follows it.
func TestCursorInsideGrapheme(t *testing.T) {
	for _, tt := range []struct {
		name    string
		content string
		width   int
		from    int // columns of the character's first rune and of the one after it
		to      int
		insert  bool
		wantRow int
		wantCol int
		want    string
	}{
		{name: "zwj sequence", content: "👩\u200d💻 x", from: 0, to: 3, want: "👩\u200d💻"},
		{name: "second flag", content: "🇷🇴🇬🇧 x", from: 2, to: 4, wantCol: 2, want: "🇬🇧"},
		{name: "after a tab", content: "a\t👩\u200d💻 x", from: 2, to: 5, wantCol: 4, want: "👩\u200d💻"},
		{name: "end of a full row", content: "abcd👍🏽", width: 6, from: 4, to: 6, wantCol: 4, want: "👍🏽"},
		{name: "wrapped row", content: "abcdef👩\u200d💻 x", width: 6, from: 6, to: 9, wantRow: 1, want: "👩\u200d💻"},
		{name: "insert mode after it", content: "👩\u200d💻 x", from: 3, to: 4, insert: true, wantCol: 2, want: " "},
		{name: "insert mode at end of line", content: "👩\u200d💻", from: 3, to: 4, insert: true, wantCol: 2, want: " "},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for col := tt.from; col < tt.to; col++ {
				width := tt.width
				if width == 0 {
					width = 20
				}
				m, _ := newCursorTestModel(width, 6, false, false)
				m.SetContent(tt.content)
				if tt.insert {
					m = typeRune('i')(m)
				}
				require.NoError(t, m.SetCursorPosition(0, col))
				require.Equal(t, col, m.editor.GetBuffer().GetCursor().Position.Col)

				row, screenCol, rows := drawnCursor(t, m)
				assert.Equal(t, tt.wantRow, row, "row with the cursor on column %d", col)
				assert.Equal(t, tt.wantCol, screenCol, "screen column with the cursor on column %d", col)
				assert.Contains(t, rows[tt.wantRow], m.getCursorStyles().Render(tt.want))
				assert.Equal(t, width, ansi.StringWidth(rows[tt.wantRow]), "row width with the cursor on column %d", col)
			}
		})
	}
}

func TestCalculateLineNumberWidth(t *testing.T) {
	m := New(80, 20)
	m.SetContent("a\nb\nc\n")

	assert.Equal(t, 5, m.calculateLineNumberWidth(9))
	assert.Equal(t, 6, m.calculateLineNumberWidth(99999))

	m.HideLineNumbers(true)
	assert.Equal(t, 0, m.calculateLineNumberWidth(9))
}

// TestSearchHighlightSpan checks that the search highlight covers the match's
// characters, not its bytes, and goes once an edit changes the match (bug 58).
func TestSearchHighlightSpan(t *testing.T) {
	m := New(40, 10)
	m.editor.SetContent([]byte("x ćeć y"))
	m.editor.ExecuteSearch("ćeć", core.SearchOptions{Wrap: true})
	var cols []int
	for col := range 7 {
		if m.overlapsSearchResult(core.Position{Row: 0, Col: col}, 1) {
			cols = append(cols, col)
		}
	}
	assert.Equal(t, []int{2, 3, 4}, cols)

	require.Nil(t, m.editor.GetBuffer().DeleteRunesAt(0, 3, 1))
	assert.False(t, m.overlapsSearchResult(core.Position{Row: 0, Col: 2}, 1))
}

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
		{name: "reverse selection over syntax", selection: reverse, syntax: true, keys: "vj", want: reverse.Foreground(keyword)},
		{name: "reverse selection over a word", selection: reverse, word: true, keys: "vj", want: reverse.Foreground(red)},
		{name: "reverse selection on the cursor line", selection: reverse, keys: "vl", want: reverse.Background(currentLine)},
		{name: "background selection over syntax", selection: theme.SelectionStyle, syntax: true, keys: "vj", want: theme.SelectionStyle.Foreground(keyword)},
		{name: "yank over syntax", selection: theme.SelectionStyle, syntax: true, keys: "yj", row: 1, want: theme.HighlightYankStyle},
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
