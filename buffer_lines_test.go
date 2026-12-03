package goeditor

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// numberedLines returns lines "line from" to "line to-1", each ending in '\n'.
func numberedLines(from, to int) string {
	var b strings.Builder
	for i := from; i < to; i++ {
		fmt.Fprintf(&b, "line %d\n", i)
	}
	return b.String()
}

// requireViewOfText checks that each row m shows holds the buffer line its
// number names, so the lines kept by bufferLines are current. Where the view
// is scrolled to isn't checked: that depends on the keys that led there.
func requireViewOfText(t *testing.T, m Model) {
	t.Helper()
	lines := m.editor.GetBuffer().GetLines()
	shown := 0
	for _, row := range strings.Split(ansi.Strip(m.viewport.View()), "\n") {
		num, text, ok := strings.Cut(strings.TrimSpace(row), " ")
		if !ok {
			continue // a row past the end of the buffer
		}
		var n int
		_, err := fmt.Sscan(num, &n)
		require.NoError(t, err, "row %q", row)
		require.Less(t, n-1, len(lines), "row %q", row)
		assert.Equal(t, lines[n-1], strings.TrimRight(text, " "), "row %q", row)
		shown++
	}
	require.Positive(t, shown)
}

// TestBufferLinesFollowChanges checks that the lines the layout and render
// keep between keys follow every kind of change: streamed appends (which
// extend them), edits by key, and edits by the host through GetBuffer.
func TestBufferLinesFollowChanges(t *testing.T) {
	m := New(40, 10)
	m.Focus()
	m.AppendBytes([]byte(numberedLines(0, 150)))
	m.AppendBytes([]byte(numberedLines(150, 300)))
	require.Equal(t, 300, m.editor.GetBuffer().LineCount())

	require.NoError(t, m.SetCursorPosition(299, 0))
	requireViewOfText(t, m)

	m = typeText("dd")(m)
	require.Equal(t, "line 298", m.editor.GetBuffer().GetLines()[298])
	requireViewOfText(t, m)

	// A host edit that keeps the line count.
	require.NoError(t, m.editor.GetBuffer().InsertRunesAt(298, 0, []rune("edited ")))
	require.NoError(t, m.SetCursorPosition(298, 0)) // lays out the view again
	requireViewOfText(t, m)
	assert.Contains(t, ansi.Strip(m.viewport.View()), "edited line 298")

	// Appending after an edit remakes the lines, then extends them again.
	m.AppendBytes([]byte(numberedLines(300, 320)))
	require.NoError(t, m.SetCursorPosition(m.editor.GetBuffer().LineCount()-1, 0))
	requireViewOfText(t, m)
	assert.Contains(t, ansi.Strip(m.viewport.View()), "line 319")
}
