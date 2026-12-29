package goeditor

import (
	"context"
	"fmt"
	"image/color"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/atotto/clipboard"
	"github.com/charmbracelet/x/ansi"
	"github.com/ionut-t/goeditor/core"
	"github.com/ionut-t/goeditor/highlighter"
)

// SearchOptions represents options for search operations
type SearchOptions struct {
	IgnoreCase bool // Case insensitive search
	SmartCase  bool // ...unless search contains uppercase
	Wrap       bool // Whether to wrap around the buffer
}

type Theme struct {
	NormalModeStyle        lipgloss.Style
	InsertModeStyle        lipgloss.Style
	VisualModeStyle        lipgloss.Style
	CommandModeStyle       lipgloss.Style
	SearchModeStyle        lipgloss.Style
	StatusLineStyle        lipgloss.Style
	CommandLineStyle       lipgloss.Style
	MessageStyle           lipgloss.Style
	LineNumberStyle        lipgloss.Style
	CurrentLineNumberStyle lipgloss.Style
	CurrentLineStyle       lipgloss.Style
	SelectionStyle         lipgloss.Style
	ErrorStyle             lipgloss.Style
	HighlightYankStyle     lipgloss.Style
	PlaceholderStyle       lipgloss.Style

	SearchHighlightStyle   lipgloss.Style
	SearchInputPromptStyle lipgloss.Style
	SearchInputTextStyle   lipgloss.Style
	SearchInputCursorStyle lipgloss.Style

	CompletionMenuItemStyle         lipgloss.Style
	CompletionMenuSelectedItemStyle lipgloss.Style
	CompletionMenuBorderStyle       lipgloss.Style
	CompletionMenuLabelStyle        lipgloss.Style
	CompletionMenuTypeStyle         lipgloss.Style
}

// DefaultTheme creates a theme with adaptive colors based on terminal background.
func DefaultTheme(isDark bool) Theme {
	// Helper closure to select the colour based on the boolean
	lightDark := func(light, dark string) color.Color {
		if isDark {
			return lipgloss.Color(dark)
		}
		return lipgloss.Color(light)
	}

	return Theme{
		NormalModeStyle: lipgloss.NewStyle().
			Background(lightDark("#179299", "#94e2d5")). // Teal
			Foreground(lightDark("#eff1f5", "#1e1e2e")).
			Bold(true),

		InsertModeStyle: lipgloss.NewStyle().
			Background(lightDark("#1e66f5", "#89b4fa")). // Blue
			Foreground(lightDark("#eff1f5", "#1e1e2e")).
			Bold(true),

		VisualModeStyle: lipgloss.NewStyle().
			Background(lightDark("#8839ef", "#cba6f7")). // Mauve
			Foreground(lightDark("#eff1f5", "#1e1e2e")).
			Bold(true),

		CommandModeStyle: lipgloss.NewStyle().
			Background(lightDark("#fe640b", "#fab387")). // Peach
			Foreground(lightDark("#eff1f5", "#1e1e2e")).
			Bold(true),

		SearchModeStyle: lipgloss.NewStyle().
			Background(lightDark("#df8e1d", "#f9e2af")). // Yellow
			Foreground(lightDark("#eff1f5", "#1e1e2e")).
			Bold(true),

		// Status and command line
		StatusLineStyle: lipgloss.NewStyle().
			Background(lightDark("#ccd0da", "#313244")). // Surface0
			Foreground(lightDark("#4c4f69", "#cdd6f4")), // Text

		CommandLineStyle: lipgloss.NewStyle().
			Background(lightDark("#eff1f5", "#1e1e2e")). // Base
			Foreground(lightDark("#4c4f69", "#cdd6f4")), // Text

		// Messages and errors
		MessageStyle: lipgloss.NewStyle().
			Foreground(lightDark("#40a02b", "#a6e3a1")), // Green

		ErrorStyle: lipgloss.NewStyle().
			Foreground(lightDark("#d20f39", "#f38ba8")). // Red
			Bold(true),

		// Line numbers
		LineNumberStyle: lipgloss.NewStyle().
			Foreground(lightDark("#9ca0b0", "#6c7086")). // Overlay0
			Width(4).
			Align(lipgloss.Right),

		CurrentLineNumberStyle: lipgloss.NewStyle().
			Foreground(lightDark("#4c4f69", "#cdd6f4")). // Text
			Width(4).
			Align(lipgloss.Right).
			Bold(true),

		// Current line highlight (subtle)
		CurrentLineStyle: lipgloss.NewStyle().
			Background(lightDark("#e6e9ef", "#2A2B3C")), // Mantle / Surface0

		// Selection highlighting
		SelectionStyle: lipgloss.NewStyle().
			Background(lightDark("#bcc0cc", "#45475a")), // Surface1

		// Yank highlight (brief flash effect)
		HighlightYankStyle: lipgloss.NewStyle().
			Background(lightDark("#209fb5", "#74c7ec")). // Sapphire
			Foreground(lightDark("#eff1f5", "#1e1e2e")).
			Bold(true),

		// Search highlighting
		SearchHighlightStyle: lipgloss.NewStyle().
			Background(lightDark("#df8e1d", "#f9e2af")). // Yellow
			Foreground(lightDark("#eff1f5", "#1e1e2e")).
			Bold(true),

		SearchInputPromptStyle: lipgloss.NewStyle().
			Foreground(lightDark("#df8e1d", "#f9e2af")). // Yellow
			Bold(true),

		SearchInputTextStyle: lipgloss.NewStyle().
			Foreground(lightDark("#4c4f69", "#cdd6f4")), // Text

		SearchInputCursorStyle: lipgloss.NewStyle().
			Foreground(lightDark("#df8e1d", "#f9e2af")), // Yellow

		// Placeholder text
		PlaceholderStyle: lipgloss.NewStyle().
			Foreground(lightDark("#8c8fa1", "#7f849c")). // Overlay1
			Italic(true),

		CompletionMenuItemStyle: lipgloss.NewStyle().
			Padding(0, 1),

		CompletionMenuSelectedItemStyle: lipgloss.NewStyle().
			Background(lightDark("#bcc0cc", "#45475a")). // Surface1
			Padding(0, 1).
			Bold(true),

		CompletionMenuBorderStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lightDark("#9ca0b0", "#6c7086")). // Overlay0
			Padding(0),

		CompletionMenuLabelStyle: lipgloss.NewStyle().
			Foreground(lightDark("#1e66f5", "#89b4fa")). // Blue
			Bold(true),

		CompletionMenuTypeStyle: lipgloss.NewStyle().
			Foreground(lightDark("#8839ef", "#cba6f7")), // Mauve
	}
}

type (
	cursorBlinkMsg         struct{}
	cursorBlinkCanceledMsg struct{}
	resumeBlinkCycleMsg    struct{}
)

type CursorMode int

const (
	CursorSteady CursorMode = iota
	CursorBlink
)

const (
	cursorBlinkInterval      = 500 * time.Millisecond
	cursorActivityResetDelay = 250 * time.Millisecond
)

type StatusLineContext struct {
	State  core.State
	Cursor core.Cursor
	Width  int
	Theme  Theme
}

type Model struct {
	editor   core.Editor
	viewport viewport.Model

	width  int
	height int

	showLineNumbers    bool
	showTildeIndicator bool
	showStatusLine     bool
	commandLineHeight  int

	theme          Theme
	StatusLineFunc func(ctx StatusLineContext) string

	err     error
	message string

	runningWrite core.WriteId // the write job running, 0 for none
	writingShown bool         // it ran long enough to show "writing…"

	disableVimMode bool

	fullVisualLayoutHeight  int  // Total number of visual lines in the entire buffer
	cursorAbsoluteVisualRow int  // Cursor's current row index in the full visual layout
	cursorPastFullRow       bool // Cursor after the end of a line whose last row is full: drawn at the start of the next row
	currentVisualTopLine    int  // Top line of the current visual slice

	visualLayoutCache               []VisualLineInfo // Cache of visual line information
	visualLayoutCacheStartRow       int              // First logical line in cache (for lazy mode)
	visualLayoutCacheStartVisualRow int              // First visual row in cache (offset for lazy mode)
	visualRowAnchors                map[int]int      // Sparse anchors: logical line -> visual row (cleared on edits)
	lastKnownLineCount              int              // Track line count to detect content changes
	cacheValidStartRow              int              // Start of cursor range for which cache is valid
	cacheValidEndRow                int              // End of cursor range for which cache is valid
	tokensTick                      uint64           // The editor's ChangedTick the highlighter's tokens describe
	lines                           []string         // The buffer's lines as strings, as of linesTick (see bufferLines)
	linesTick                       uint64           // The editor's ChangedTick lines describe
	linesSet                        bool             // Whether lines has been filled since the Model was made

	clampedCursorLogicalCol      int                      // Clamped cursor column
	highlightedWords             []highlightedWordPattern // Set by SetHighlightedWords
	extraHighlightedContextLines uint16

	isFocused        bool
	placeholder      string
	cursorMode       CursorMode
	cursorVisible    bool
	highlighter      *highlighter.Highlighter
	language         string
	highlighterTheme string

	// Completion state
	completionMenuVisible       bool
	completions                 []core.Completion
	completionContext           core.CompletionContext
	selectedCompletionIdx       int
	completionWindowStart       int // index of the first visible item in the sliding window
	autoTriggerEnabled          bool
	lastCompletionRequest       time.Time
	completionDebounceTime      time.Duration
	precomputedCompletionStyles completionStyles
	// completionDismissedWord tracks the word prefix that was typed when the user
	// pressed Escape to dismiss the menu. Auto-trigger is suppressed while the
	// typed prefix still matches this value, so the menu doesn't immediately
	// reopen on the next keystroke.
	completionDismissedWord  string
	completionMenuMaxVisible int

	// listening is shared by every copy of the Model: true while a
	// listenForEditorUpdate command is waiting on the signal channel, so at
	// most one goroutine ever waits however many messages Update handles.
	listening *atomic.Bool

	cursorBlinkCancel context.CancelFunc
	clearMsgCancel    context.CancelFunc
	clearYankCancel   context.CancelFunc
}

type ErrorMsg struct {
	ID    core.ErrorId
	Error error
}

// SaveMsg is sent after a write succeeded (see SetWriteFunc), so the host can
// update its own state: Path is the file name typed after :w (nil for the
// current file) and Content the text written. The file is already written.
type SaveMsg struct {
	Path    *string
	Content string
}

type QuitMsg struct{}

// OpenMsg is sent by gx with the URL or file name to open, as written in the
// buffer (a file name may be relative or start with ~). The editor opens
// nothing itself; call OpenWithSystem to use the system's default handler.
// Target is buffer text, so it can name any URL scheme or local program:
// check it first when the buffer may hold untrusted text.
type OpenMsg struct {
	Target string
}

type clearMsg struct{}

type commandMsg struct{}

type enterSearchMode struct{}

type exitSearchMode struct{}

// yankedMsg is an internal message indicating that content has been yanked.
// It handles the visual feedback for yanked content and dispatches the YankMsg to the consumer.
type yankedMsg struct {
	Content string
}

type YankMsg struct {
	Content string
}

type clearYankMsg struct{}

type PasteMsg struct {
	Content string
}

type RenameMsg struct {
	FileName string
}

type DeleteFileMsg struct{}

type RelativeNumbersChangeMsg struct {
	Enabled bool
}

type DeleteMsg struct {
	Content string
}

// UndoMsg, RedoMsg and UndoLineMsg carry the edits applied to the buffer, in
// order (see core.TextEdit).
type UndoMsg struct {
	Edits []core.TextEdit
}

type RedoMsg struct {
	Edits []core.TextEdit
}

type UndoLineMsg struct {
	Edits []core.TextEdit
}

type SearchResultsMsg struct {
	Positions []core.Position
}

type CompletionRequestMsg struct {
	Context core.CompletionContext
}

type CompletionResponseMsg struct {
	Completions []core.Completion
	Context     core.CompletionContext
}

type CompletionDebounceMsg struct {
	TriggerChar string
	Timestamp   time.Time
}

// mapTimeoutMsg fires when 'timeoutlen' expires for keys the editor is holding
// to see whether they complete a longer mapping. The token identifies the run
// of held keys, so a message that arrives after they were resolved by a further
// keypress is discarded rather than acting on whatever is pending by then.
type mapTimeoutMsg struct {
	token core.MapToken
}

// writeDoneMsg is the result of a write job. editor tells apart the writes of
// several editors in one program.
type writeDoneMsg struct {
	editor core.Editor
	id     core.WriteId
	err    error
}

// writingSlowMsg says a write job has been running for
// writingIndicatorDelay: if it still is, the command line shows "writing…".
type writingSlowMsg struct {
	editor core.Editor
	id     core.WriteId
}

func (m *Model) dispatchClearMsg(duration time.Duration) tea.Cmd {
	if m.clearMsgCancel != nil {
		m.clearMsgCancel()
	}

	ctx, cancel := context.WithTimeout(context.Background(), duration)
	m.clearMsgCancel = cancel

	return func() tea.Msg {
		defer cancel()
		<-ctx.Done()
		if ctx.Err() == context.DeadlineExceeded {
			return clearMsg{}
		}
		return nil
	}
}

func (m *Model) dispatchClearYankMsg() tea.Cmd {
	// Cancel any existing yank clear timer
	if m.clearYankCancel != nil {
		m.clearYankCancel()
	}

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	m.clearYankCancel = cancel

	return func() tea.Msg {
		defer cancel()
		<-ctx.Done()
		if ctx.Err() == context.DeadlineExceeded {
			return clearYankMsg{}
		}
		return nil
	}
}

type clipboardImpl struct{}

func (c *clipboardImpl) Write(text string) error {
	return clipboard.WriteAll(text)
}

func (c *clipboardImpl) Read() (string, error) {
	return clipboard.ReadAll()
}

// Option configures a Model.
type Option func(*modelConfig)

type modelConfig struct {
	clipboard core.Clipboard
	// isDark picks the default theme. The editor never asks the terminal, so
	// it defaults to dark.
	isDark bool
}

func New(width, height int, opts ...Option) Model {
	cfg := &modelConfig{
		clipboard: &clipboardImpl{},
		isDark:    true,
	}
	for _, opt := range opts {
		opt(cfg)
	}
	texteditor := core.New(cfg.clipboard)
	// The core counts scrolling in screen rows, so it needs to know how lines wrap.
	texteditor.SetLineHeightFunc(lineRows)
	vp := viewport.New(viewport.WithWidth(width), viewport.WithHeight(height))
	texteditor.SetSearchOptions(core.SearchOptions{
		IgnoreCase: true,
		SmartCase:  true,
		Wrap:       true,
	})

	defaultTheme := DefaultTheme(cfg.isDark)

	m := Model{
		editor:            texteditor,
		viewport:          vp,
		showLineNumbers:   true,
		showStatusLine:    true,
		commandLineHeight: 1,
		theme:             defaultTheme,
		cursorMode:        CursorSteady,
		cursorVisible:     true,

		autoTriggerEnabled:          false,
		completionDebounceTime:      300 * time.Millisecond,
		precomputedCompletionStyles: setupCompletionStyles(defaultTheme),
		completionMenuMaxVisible:    10,
		listening:                   new(atomic.Bool),
	}

	m.SetSize(width, height)

	return m
}

// WithDarkBackground tells the editor whether the terminal background is dark,
// which picks the default theme. Without it the editor assumes a dark
// background: it never asks the terminal itself, because the query blocks and
// competes with Bubble Tea for stdin. Hosts that know the answer pass it here;
// hosts that learn it after creating the editor, from tea.BackgroundColorMsg,
// call WithTheme(DefaultTheme(msg.IsDark())).
func WithDarkBackground(isDark bool) Option {
	return func(c *modelConfig) {
		c.isDark = isDark
	}
}

// WithClipboard sets the clipboard the editor uses as its unnamed register,
// as Vim's clipboard=unnamedplus does: every yank, delete and change writes
// it, and p and P read it. By default the system clipboard is used via
// github.com/atotto/clipboard. Use this to supply an OSC 52 implementation
// for headless/SSH environments. A nil cb leaves the system clipboard alone:
// the editor keeps its registers itself, and p and P put the last yank or
// delete.
func WithClipboard(cb core.Clipboard) Option {
	return func(c *modelConfig) {
		c.clipboard = cb
	}
}

func (m *Model) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.viewport.SetWidth(width)
	viewportHeight := max(0, height-m.bottomRows())
	m.viewport.SetHeight(viewportHeight)

	lineNumWidth := 0
	if m.showLineNumbers {
		maxLineNum := m.editor.GetBuffer().LineCount()
		maxWidth := len(strconv.Itoa(max(1, maxLineNum)))
		lineNumWidth = max(4, maxWidth) + 1
		lineNumWidth = min(lineNumWidth, 10)
	}
	availableWidth := m.viewport.Width() - lineNumWidth
	if availableWidth <= 0 {
		availableWidth = 1
	}

	state := m.editor.GetState()
	state.ViewportWidth = m.viewport.Width()
	state.AvailableWidth = availableWidth
	state.ViewportHeight = viewportHeight
	m.editor.SetState(state)

	// Recalculate layout if dimensions changed and we have content
	if !m.editor.GetBuffer().IsEmpty() {
		m.handleContentChange()
	}

	m.updateVisualTopLine()
	m.renderVisibleSlice()
}

// SetBytes sets the content of the core.
func (m *Model) SetBytes(content []byte) {
	m.editor.SetContent(content)
	m.handleContentChange()
	m.renderVisibleSlice()
}

// AppendBytes adds p at the end of the buffer as text that arrived from
// outside, such as a command's output streamed into the editor. Only whole
// lines are added: bytes after the last '\n' are held until a later call
// completes the line or FlushAppend is called. Each line goes below the
// current last line, except that the first append to an empty, unmodified
// buffer replaces its empty line.
//
// Nothing the user owns changes: the cursor, the scroll position, the mode,
// the status line, a selection, undo and redo, '.', and HasChanges. The text
// isn't an undo step and counts as saved. To follow the end, move the cursor
// after the call, for example when it was on the last line:
//
//	follow := m.GetEditor().GetBuffer().GetCursor().Position.Row == lastRow
//	m.AppendBytes(chunk)
//	if follow { m.SetCursorPosition(newLastRow, 0) }
//
// Call it from Update (for example on a message carrying a chunk read by a
// goroutine): like every other method, it isn't safe from other goroutines.
// SetBytes and SetContent drop held bytes.
func (m *Model) AppendBytes(p []byte) {
	m.appendAndRefresh(func() { m.editor.AppendBytes(p) })
}

// FlushAppend adds a partial line held by AppendBytes, if any, as the last
// line. Call it when the stream ends. The next AppendBytes starts a new line.
func (m *Model) FlushAppend() {
	m.appendAndRefresh(m.editor.FlushAppend)
}

// appendAndRefresh runs an append and, when it added text, refreshes the
// caches and the view as SetBytes does. A chunk with no complete line
// changes nothing on screen.
func (m *Model) appendAndRefresh(add func()) {
	buf := m.editor.GetBuffer()
	rows, empty := buf.LineCount(), buf.IsEmpty()
	tick := m.editor.ChangedTick()
	add()
	if buf.LineCount() == rows && buf.IsEmpty() == empty {
		return
	}
	if !empty {
		m.extendLines(tick, rows)
	}
	m.handleContentChange()
	m.renderVisibleSlice()
}

// extendLines brings bufferLines' copy up to date after an append, which
// adds lines below the last and changes none of the first rows, by
// converting only the new lines: a stream would otherwise copy the whole
// text on each chunk. A copy that wasn't current before the append is left
// for bufferLines to remake. Not for the append that replaces an empty
// buffer's line.
func (m *Model) extendLines(before uint64, rows int) {
	if !m.linesSet || m.linesTick != before || len(m.lines) != rows {
		return
	}
	buf := m.editor.GetBuffer()
	for i := rows; i < buf.LineCount(); i++ {
		m.lines = append(m.lines, string(buf.GetLineRunes(i)))
	}
	m.linesTick = m.editor.ChangedTick()
}

// SetContent sets the content of the editor from a string.
func (m *Model) SetContent(content string) {
	m.SetBytes([]byte(content))
}

// WithTheme allows setting a custom theme for the core.
func (m *Model) WithTheme(theme Theme) {
	m.theme = theme

	m.precomputedCompletionStyles = setupCompletionStyles(theme)
}

// commandLineStyles are the styles of a command line being edited: its
// prompt, its text, and the cursor cell (drawn in reverse video).
type commandLineStyles struct {
	prompt, text, cursor lipgloss.Style
}

// editedCommandLineStyles returns the styles for the ':' command line, or for
// the '/' and '?' search line, which has the theme's SearchInput styles. Each
// rendered piece ends in an SGR reset, which would drop the background of the
// surrounding command line, so the search styles carry the command line
// background themselves (unless the theme gives them one of their own).
func editedCommandLineStyles(theme Theme, search bool) commandLineStyles {
	if !search {
		s := theme.CommandLineStyle
		return commandLineStyles{prompt: s, text: s, cursor: s}
	}
	bg := theme.CommandLineStyle.GetBackground()
	withBg := func(s lipgloss.Style) lipgloss.Style {
		if _, none := s.GetBackground().(lipgloss.NoColor); none {
			return s.Background(bg)
		}
		return s
	}
	return commandLineStyles{
		prompt: withBg(theme.SearchInputPromptStyle),
		text:   withBg(theme.SearchInputTextStyle),
		cursor: withBg(theme.SearchInputCursorStyle),
	}
}

// WithSearchOptions allows setting custom search options.
func (m *Model) WithSearchOptions(options SearchOptions) {
	m.editor.SetSearchOptions(core.SearchOptions{
		IgnoreCase: options.IgnoreCase,
		SmartCase:  options.SmartCase,
		Wrap:       options.Wrap,
	})
}

// SetLanguage sets the programming language for syntax highlighting.
//
// If the language is empty, syntax highlighting will be disabled.
//
// The theme parameter allows specifying a Chroma theme for the syntax highlighter.
// For a full list of available themes, see: https://github.com/alecthomas/chroma/blob/master/styles
func (m *Model) SetLanguage(language string, theme string) {
	if m.language == language && m.highlighterTheme == theme {
		return
	}

	m.language = language
	m.highlighterTheme = theme
	if language == "" {
		m.highlighter = nil
		m.renderVisibleSlice()
		return
	}

	m.highlighter = highlighter.New(language, theme)

	m.renderVisibleSlice()
}

// SetExtraWordChars allows specifying additional characters to be considered part of words for cursor movement and selection.
// By default, the editor classes characters as Vim does: letters, digits and underscores
// are word characters, and emoji, CJK, kana and hangul are words of their own.
// This method allows to include additional characters (e.g., hyphens, dots).
func (m *Model) SetExtraWordChars(chars ...rune) {
	m.editor.SetExtraWordChars(chars...)
}

// SetExtraHighlightedContextLines sets the number of extra lines to tokenise above and below the
// visible viewport. The default is 0.
//
// The lexer starts at the first line of the range, so a construct spanning several lines (a Go raw
// string or block comment, a Python docstring, a Markdown HTML comment) whose first line is above the
// range is coloured wrongly; context lines bring that first line into the range. Markdown code blocks
// and YAML frontmatter don't need them: the range always starts at the opening line of a block it
// starts in, and ends at the closing line of a block it cuts.
//
// The cost is in scrolling, not in file size: every scroll step lexes the viewport plus twice this
// many lines again, while keys that change no text lex nothing.
func (m *Model) SetExtraHighlightedContextLines(lines uint16) {
	m.extraHighlightedContextLines = lines
	m.renderVisibleSlice()
}

// WithSyntaxHighlighter allows setting a custom syntax highlighter.
func (m *Model) WithSyntaxHighlighter(hl *highlighter.Highlighter) {
	m.highlighter = hl
	m.renderVisibleSlice()
}

// WithCompletionAutoTrigger enables or disables auto-trigger completions.
func (m *Model) WithCompletionAutoTrigger(enabled bool) {
	m.autoTriggerEnabled = enabled
}

// WithCompletionDebounce sets the debounce time for auto-trigger completions.
func (m *Model) WithCompletionDebounce(duration time.Duration) {
	m.completionDebounceTime = duration
}

// SetCompletions sends completion results to the editor to be displayed in the completion menu.
func (m Model) SetCompletions(completions []core.Completion, context core.CompletionContext) {
	m.editor.DispatchSignal(
		core.NewCompletionResponseSignal(completions, context),
	)
}

// IsCompletionMenuVisible reports whether the completion menu is open. While it
// is, keys such as Esc, Enter and Tab act on the menu, so a host that binds
// any of them itself can check this to leave them to the editor.
func (m Model) IsCompletionMenuVisible() bool {
	return m.completionMenuVisible
}

// SetCompletionMenuMaxVisibleItems sets the maximum number of visible items in the completion menu.
func (m *Model) SetCompletionMenuMaxVisibleItems(max int) {
	m.completionMenuMaxVisible = max
}

// DispatchMessage allows setting a message to be displayed in the command line for a specified duration.
func (m *Model) DispatchMessage(message string, duration time.Duration) tea.Cmd {
	m.message = message
	m.err = nil

	return m.dispatchClearMsg(duration)
}

// DispatchError allows setting an error to be displayed in the command line for a specified duration.
func (m *Model) DispatchError(err error, duration time.Duration) tea.Cmd {
	m.err = err
	m.message = ""

	return m.dispatchClearMsg(duration)
}

// HideLineNumbers controls whether to show line numbers in the viewport.
func (m *Model) HideLineNumbers(hide bool) {
	m.showLineNumbers = !hide
}

// ShowLineNumbers controls whether to show relative line numbers in the viewport.
// If Vim mode is disabled, this will not have any effect.
// If line numbers are hidden, this will not have any effect.
func (m *Model) ShowRelativeLineNumbers(show bool) {
	if m.disableVimMode {
		return
	}

	m.editor.ShowRelativeLineNumbers(show)
}

// ShowTildeIndicator controls whether to show the tilde indicator in the viewport.
// If line numbers are hidden, this will not have any effect.
func (m *Model) ShowTildeIndicator(show bool) {
	m.showTildeIndicator = show
}

// HideStatusLine controls whether to show the status line at the bottom of the viewport.
// A hidden status line gives its row to the editor.
// If Vim mode is disabled, this will not have any effect.
func (m *Model) HideStatusLine(hide bool) {
	m.showStatusLine = !hide
	m.applyBottomRows()
}

// SetCommandLineHeight sets how many rows the command line gets, like Vim's
// 'cmdheight'. The default is 1. With 0 the command line shares the status
// line's row: the status line is shown until there is something to type or
// report (a ':' command, a search, a message or an error), which then takes
// its place. Values above 1 are treated as 1.
//
// This applies to a custom StatusLineFunc too: while the command line holds
// the row, the custom status line isn't drawn, so it never shows the command
// or search modes.
func (m *Model) SetCommandLineHeight(height int) {
	m.commandLineHeight = min(max(height, 0), 1)
	m.applyBottomRows()
}

// bottomRows is the number of rows below the viewport: the status line and
// the command line. The command line only gets a row when command or search
// mode can use it, and with a command line height of 0 it shares the status
// line's row.
func (m Model) bottomRows() int {
	if m.disableVimMode {
		return 0
	}

	rows := 0
	if m.showStatusLine {
		rows++
	}

	state := m.editor.GetState()
	if state.WithCommandMode || state.WithSearchMode {
		rows++
	}

	if m.commandLineHeight == 0 {
		return min(rows, 1)
	}
	return rows
}

// applyBottomRows resizes the viewport after a change to which rows sit below it.
func (m *Model) applyBottomRows() {
	if m.viewport.Height() != max(0, m.height-m.bottomRows()) {
		m.SetSize(m.width, m.height)
	}
}

// GetSavedContent returns the saved content of the editor buffer
// This content is what was last saved to disk, and may not reflect the current state of the core.
// It is useful for operations that require the last saved state, such as saving to a file.
func (m *Model) GetSavedContent() string {
	return m.editor.GetBuffer().GetSavedContent()
}

// GetCurrentContent returns the current content of the editor buffer.
// This content may not be saved yet, as it reflects the current state of the core.
func (m *Model) GetCurrentContent() string {
	return m.editor.GetBuffer().GetCurrentContent()
}

// HasChanges checks if the editor has unsaved changes
func (m *Model) HasChanges() bool {
	return m.editor.GetBuffer().IsModified()
}

// Map installs a key mapping, the programmatic equivalent of Vim's :map family.
// Both sides use Vim key notation, so a Ctrl combination is written "<C-r>", the
// Escape key "<Esc>", and "<Nop>" disables a key entirely.
//
// Pass noremap to keep the right-hand side from being re-mapped (:noremap);
// without it the replacement is itself resolved against the mappings, so one
// mapping can build on another.
//
//	m.Map(core.MapNormal, "U", "<C-r>", true) // U redoes, as in older versions
//	m.Map(core.MapInsert, "jk", "<Esc>", true)
//	m.Map(core.MapNormal, "Y", "y$", true)    // the RHS re-enters the parser
func (m *Model) Map(modes core.MapMode, lhs, rhs string, noremap bool) error {
	return m.editor.Map(modes, lhs, rhs, noremap)
}

// Unmap removes the mapping for lhs from the given modes.
func (m *Model) Unmap(modes core.MapMode, lhs string) error {
	return m.editor.Unmap(modes, lhs)
}

// ClearMappings removes every mapping for the given modes.
func (m *Model) ClearMappings(modes core.MapMode) {
	m.editor.ClearMappings(modes)
}

// Mappings returns the mappings registered for a single mode.
func (m *Model) Mappings(mode core.MapMode) []core.Mapping {
	return m.editor.Mappings(mode)
}

// SetMapLeader sets what <leader> expands to in mappings defined from now on.
// It defaults to a backslash, as in Vim.
func (m *Model) SetMapLeader(leader string) {
	m.editor.SetMapLeader(leader)
}

// SetMapTimeoutLen sets 'timeoutlen': how long a key sequence that both
// completes one mapping and starts a longer one waits for the next key before
// the shorter mapping runs. It defaults to one second, as in Vim.
func (m *Model) SetMapTimeoutLen(d time.Duration) {
	m.editor.SetMapTimeoutLen(d)
}

// SetMapTimeout sets 'timeout'. Disabling it makes an ambiguous mapping wait
// indefinitely for the key that resolves it instead of timing out.
func (m *Model) SetMapTimeout(enabled bool) {
	m.editor.SetMapTimeout(enabled)
}

// SetWriteFunc sets how :w, :wq and :x write the buffer: to a file, a
// database, an API, anywhere. Without one they fail with core.ErrNoWriteFunc
// and the buffer stays modified.
//
// f runs synchronously, inside the command, with the text typed after it
// (a file name, or nil when there is none) and the buffer's text. It may read
// and change host state. A quick write is done right there, returning a nil
// job:
//
//	m.SetWriteFunc(func(path *string, content string) (core.WriteJob, error) {
//		name := doc.name
//		if path != nil {
//			name = *path
//		}
//		return nil, os.WriteFile(name, []byte(content), 0o644)
//	})
//
// A write slow enough to freeze the screen (a network call) returns a job
// instead. The editor runs it in a tea.Cmd, so typing goes on, and shows
// "writing…" on the command line if it takes a while. The job runs on another
// goroutine, so it uses only what f captured:
//
//	m.SetWriteFunc(func(_ *string, content string) (core.WriteJob, error) {
//		id := doc.id // read host state here, not in the job
//		return func(ctx context.Context) error {
//			ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
//			defer cancel()
//			return api.Save(ctx, id, content)
//		}, nil
//	})
//
// Either way the buffer counts as saved only once the write succeeded, and
// only the text written: anything typed during a job stays modified. SaveMsg
// follows. A failure comes back as an ErrorMsg with ID
// core.ErrFailedToSaveId; the buffer stays modified, so :q refuses to quit
// and :wq and :x stay open, as in Vim. A panic in a job is reported the same
// way.
//
// Jobs run one at a time, in order. :wq, :x and :q wait for pending jobs
// before quitting; :q! quits at once and cancels the running job's context.
//
// Neither f nor a job may call the editor; return errors instead. A job's
// result reaches the editor through Update, so pass every message on to it.
func (m *Model) SetWriteFunc(f core.WriteFunc) {
	m.editor.SetWriteFunc(f)
}

// Writing reports whether a write is queued or running. A host that quits on
// its own (Ctrl+C) can check it to avoid cutting a write off.
func (m *Model) Writing() bool {
	return m.editor.Writing()
}

// writingIndicatorDelay is how long a write job runs before the command line
// shows "writing…", so quick jobs don't flash it.
const writingIndicatorDelay = 300 * time.Millisecond

// writeCmd runs the next queued write job, if none is running, and reports
// its result back to Update as a writeDoneMsg.
func (m *Model) writeCmd() tea.Cmd {
	req, ok := m.editor.NextWrite()
	if !ok {
		return nil
	}
	m.runningWrite = req.ID()
	ed := m.editor
	return tea.Batch(
		func() tea.Msg {
			return writeDoneMsg{editor: ed, id: req.ID(), err: req.Run()}
		},
		tea.Tick(writingIndicatorDelay, func(time.Time) tea.Msg {
			return writingSlowMsg{editor: ed, id: req.ID()}
		}),
	)
}

// SetMoveAcrossLines sets whether h, l and the arrow keys move to the previous
// or next line at a line boundary, like adding <,>,[,],h,l to Vim's
// 'whichwrap'. It is off by default, matching Vim, where only <BS> and <Space>
// cross lines. With Vim mode disabled, the arrow keys always cross lines.
func (m *Model) SetMoveAcrossLines(enabled bool) {
	m.editor.SetMoveAcrossLines(enabled)
}

// CommandLineHistory returns the commands or searches the user has entered,
// oldest first. Pass core.CommandHistory for ':' commands or
// core.SearchHistory for searches.
//
// The editor forgets its history when it is closed. To keep it between
// sessions, save what this returns when your app quits and pass it to
// SetCommandLineHistory on the next start:
//
//	saved := m.CommandLineHistory(core.CommandHistory)
//	// ... next session:
//	m.SetCommandLineHistory(core.CommandHistory, saved)
//
// The returned slice is a copy, so it is safe to keep or modify.
func (m *Model) CommandLineHistory(kind core.HistoryKind) []string {
	return m.editor.CommandLineHistory(kind)
}

// SetCommandLineHistory replaces the command or search history with entries,
// listed oldest first, usually ones saved earlier with CommandLineHistory. The
// user can then bring them back with the Up and Down keys.
//
// Empty entries are skipped and duplicates are kept once, at their latest
// position. If there are more entries than the history size, only the newest
// ones are kept.
func (m *Model) SetCommandLineHistory(kind core.HistoryKind, entries []string) {
	m.editor.SetCommandLineHistory(kind, entries)
}

// SetCommandLineHistorySize sets how many entries the command history and the
// search history each keep. The default is 200 (core.DefaultHistorySize), and
// 0 turns history off. When a history is full, the oldest entry is dropped.
//
// This is the same setting as ":set history". It does not affect undo; use
// SetMaxHistory for that.
func (m *Model) SetCommandLineHistorySize(n int) {
	m.editor.SetCommandLineHistorySize(n)
}

// mapTimeoutCmd starts the 'timeoutlen' timer when the editor is holding keys
// that a later key could still turn into a longer mapping. The core has no
// timers of its own, so nothing else will resolve them.
func (m Model) mapTimeoutCmd() tea.Cmd {
	d, token, ok := m.editor.PendingMapTimeout()
	if !ok {
		return nil
	}

	return tea.Tick(d, func(time.Time) tea.Msg {
		return mapTimeoutMsg{token: token}
	})
}

// GetEditor returns the underlying editor instance
func (m *Model) GetEditor() core.Editor {
	return m.editor
}

// DisableVimMode allows disabling Vim mode in the core.
// This will disable all Vim-specific features and revert to a simpler text editor mode.
// If Vim mode is disabled, the editor will not respond to Vim keybindings.
func (m *Model) DisableVimMode(disable bool) {
	m.disableVimMode = disable
	m.editor.DisableVimMode(disable)
	m.applyBottomRows()
}

// DisableCommandMode allows disabling command mode in the core.
// This will disable the command mode functionality, meaning the editor will not respond to command mode keybindings.
// Once command and search mode are both disabled the command line row is given to the editor,
// and messages and errors are shown on the status line instead. If the status line is hidden
// too, messages and errors aren't shown at all.
func (m *Model) DisableCommandMode(disable bool) {
	m.editor.DisableCommandMode(disable)
	m.applyBottomRows()
}

// DisableInsertMode allows disabling insert mode in the core.
// This will disable the insert mode functionality, meaning the editor will not respond to insert mode keybindings
// and will prevent text modifications.
func (m *Model) DisableInsertMode(disable bool) {
	m.editor.DisableInsertMode(disable)
}

// DisableVisualMode allows disabling visual mode in the core.
// This will disable the visual mode functionality, meaning the editor will not respond to visual mode keybindings.
func (m *Model) DisableVisualMode(disable bool) {
	m.editor.DisableVisualMode(disable)
}

// DisableVisualLineMode allows disabling visual line mode in the core.
// This will disable the visual line mode functionality, meaning the editor will not respond to visual line mode keybindings.
func (m *Model) DisableVisualLineMode(disable bool) {
	m.editor.DisableVisualLineMode(disable)
}

// DisableSearchMode allows disabling search mode in the core.
// This will disable the search functionality, meaning the editor will not respond to '/' and '?'.
// Once command and search mode are both disabled the command line row is given to the editor,
// and messages and errors are shown on the status line instead. If the status line is hidden
// too, messages and errors aren't shown at all.
func (m *Model) DisableSearchMode(disable bool) {
	m.editor.DisableSearchMode(disable)
	m.applyBottomRows()
}

// SetHighlightedWords allows setting highlighted words in the core.
// These words will be styled with the provided lipgloss styles.
// This is useful for highlighting specific keywords or phrases in the text.
// The editor reads words once: to change them, call it again with the new
// map, not by changing the map passed before.
func (m *Model) SetHighlightedWords(words map[string]lipgloss.Style) {
	m.highlightedWords = make([]highlightedWordPattern, 0, len(words))
	for word, style := range words {
		if word != "" {
			m.highlightedWords = append(m.highlightedWords, highlightedWordPattern{runes: []rune(word), style: style})
		}
	}
}

// Focus sets the editor to focused state.
func (m *Model) Focus() {
	m.isFocused = true
}

// Blur sets the editor to unfocused state.
func (m *Model) Blur() {
	m.isFocused = false
}

// IsFocused returns whether the editor is currently focused.
func (m *Model) IsFocused() bool {
	return m.isFocused
}

// IsNormalMode returns whether the editor is in normal mode.
func (m *Model) IsNormalMode() bool {
	return m.editor.IsNormalMode()
}

// IsInsertMode returns whether the editor is in insert mode.
func (m *Model) IsInsertMode() bool {
	return m.editor.IsInsertMode()
}

// IsVisualMode returns whether the editor is in visual mode.
func (m *Model) IsVisualMode() bool {
	return m.editor.IsVisualMode()
}

// IsVisualLineMode returns whether the editor is in visual line mode.
func (m *Model) IsVisualLineMode() bool {
	return m.editor.IsVisualLineMode()
}

// IsCommandMode returns whether the editor is in command mode.
func (m *Model) IsCommandMode() bool {
	return m.editor.IsCommandMode()
}

// IsSearchMode returns whether the editor is in search mode.
func (m *Model) IsSearchMode() bool {
	return m.editor.IsSearchMode()
}

// CommandPending reports whether a command is part way typed (a count, an
// operator waiting for its motion, a g/z prefix, the character after f/t/r,
// or keys held for a mapping). A host that moves the cursor itself, such as
// one following AppendBytes output, waits until it is false.
func (m *Model) CommandPending() bool {
	return m.editor.CommandPending()
}

// SetNormalMode sets the editor to normal mode.
func (m *Model) SetNormalMode() {
	m.editor.SetNormalMode()
}

// SetInsertMode sets the editor to insert mode.
func (m *Model) SetInsertMode() {
	m.editor.SetInsertMode()
}

// SetVisualMode sets the editor to visual mode.
func (m *Model) SetVisualMode() {
	m.editor.SetVisualMode()
}

// SetVisualLineMode sets the editor to visual line mode.
func (m *Model) SetVisualLineMode() {
	m.editor.SetVisualLineMode()
}

// SetCommandMode sets the editor to command mode.
func (m *Model) SetCommandMode() {
	m.editor.SetCommandMode()
}

// SetPlaceholder sets the placeholder text for the core.
func (m *Model) SetPlaceholder(placeholder string) {
	m.placeholder = placeholder
}

// IsEmpty checks if the editor buffer is empty.
func (m *Model) IsEmpty() bool {
	return m.editor.GetBuffer().IsEmpty()
}

// SetCursorMode sets the cursor mode for the core.
// It can be either CursorSteady or CursorBlink.
//
// Warning: Enabling CursorBlink may have performance implications.
func (m *Model) SetCursorMode(mode CursorMode) {
	m.cursorMode = mode
	m.cursorVisible = m.isFocused
}

// SetCursorPosition sets the cursor position in the core.
func (m *Model) SetCursorPosition(row, col int) error {
	if row < 0 || col < 0 {
		return fmt.Errorf("invalid cursor position: (%d, %d)", row, col)
	}

	if m.editor.GetBuffer().IsEmpty() {
		return fmt.Errorf("cannot set cursor position on an empty buffer")
	}

	cursor := m.editor.GetBuffer().GetCursor()
	cursor.Position.Row = row
	cursor.Position.Col = col

	cursor.Position.Row = max(0, cursor.Position.Row)
	cursor.Position.Col = max(0, cursor.Position.Col)

	m.editor.GetBuffer().SetCursor(cursor)
	m.scrollToCursor()

	return nil
}

// SetCursorPositionEnd sets the cursor position to the end of the editor buffer.
func (m *Model) SetCursorPositionEnd() error {
	if m.editor.GetBuffer().IsEmpty() {
		return fmt.Errorf("cannot set cursor position on an empty buffer")
	}

	cursor := m.editor.GetBuffer().GetCursor()
	lastLine := m.editor.GetBuffer().LineCount() - 1
	cursor.Position.Row = max(0, lastLine)
	cursor.Position.Col = m.editor.GetBuffer().LineRuneCount(lastLine)

	m.editor.GetBuffer().SetCursor(cursor)
	m.scrollToCursor()

	return nil
}

// scrollToCursor recalculates the layout around the cursor, scrolls it into
// view and renders, so a programmatic cursor move shows up immediately.
func (m *Model) scrollToCursor() {
	m.calculateVisualMetrics()
	m.updateVisualTopLine()
	m.renderVisibleSlice()
}

// GetCursorPosition returns the current cursor position in the core.
func (m Model) GetCursorPosition() core.Position {
	return m.editor.GetBuffer().GetCursor().Position
}

func (m Model) Init() tea.Cmd {
	return m.listenForEditorUpdate()
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if !m.IsFocused() {
			break
		}

		// One key press can carry several runes: a grapheme cluster typed as
		// one character (e + U+0301, a flag, a ZWJ emoji) or a Kitty keyboard
		// event's associated text. The core takes one rune per key, so feed
		// them one at a time, as if typed in a row.
		if press, ok := msg.(tea.KeyPressMsg); ok && utf8.RuneCountInString(press.Text) > 1 {
			for _, r := range press.Text {
				var cmd tea.Cmd
				m, cmd = m.Update(tea.KeyPressMsg{Code: r, Text: string(r), Mod: press.Mod})
				cmds = append(cmds, cmd)
			}
			return m, tea.Batch(cmds...)
		}

		keyEvent := convertBubbleKey(msg)
		skipNormalKeyHandling := false

		// Manual completion trigger: Ctrl+Space in Insert mode
		if keyEvent.Key == core.KeySpace && keyEvent.Modifiers&core.ModCtrl != 0 {
			if m.editor.IsInsertMode() {
				m.completionContext = m.editor.TriggerCompletion(core.CompletionTriggerManual, "")
				return m, tea.Batch(cmds...)
			}
		}

		// Completion menu navigation
		if m.completionMenuVisible {
			switch {
			case keyEvent.Key == core.KeyEscape || keyEvent.IsCtrl('e'):
				// Record the current word prefix so auto-trigger is suppressed
				// until the user types a new character that changes the prefix.
				m.completionDismissedWord = m.completionContext.TextBeforeCursor
				m.completionMenuVisible = false
				m.completions = nil
				m.selectedCompletionIdx = 0
				m.completionWindowStart = 0
				skipNormalKeyHandling = true
			case keyEvent.Key == core.KeyEnter || keyEvent.Key == core.KeyTab || keyEvent.IsCtrl('y'):
				cmds = append(cmds, m.insertCompletion())
				skipNormalKeyHandling = true
			case keyEvent.Key == core.KeyUp || keyEvent.IsCtrl('p'):
				last := len(m.completions) - 1
				if m.selectedCompletionIdx > 0 {
					m.selectedCompletionIdx--
				} else {
					// wrap to bottom
					m.selectedCompletionIdx = last
					m.completionWindowStart = max(0, last-m.completionMenuMaxVisible+1)
				}
				if m.selectedCompletionIdx < m.completionWindowStart {
					m.completionWindowStart--
				}
				skipNormalKeyHandling = true
			case keyEvent.Key == core.KeyDown || keyEvent.IsCtrl('n'):
				if m.selectedCompletionIdx < len(m.completions)-1 {
					m.selectedCompletionIdx++
				} else {
					// wrap to top
					m.selectedCompletionIdx = 0
					m.completionWindowStart = 0
				}
				if m.selectedCompletionIdx >= m.completionWindowStart+m.completionMenuMaxVisible {
					m.completionWindowStart++
				}
				skipNormalKeyHandling = true
			}
		}

		var err *core.EditorError
		if !skipNormalKeyHandling {
			err = m.editor.HandleKey(keyEvent)

			// The key may have been held back to see whether it starts a longer
			// mapping; if so it needs a timer to eventually settle it.
			if cmd := m.mapTimeoutCmd(); cmd != nil {
				cmds = append(cmds, cmd)
			}
		}
		if err != nil {
			cmds = append(cmds, func() tea.Msg {
				return ErrorMsg{ID: err.ID(), Error: err}
			})
		}

		// Auto-trigger handling — runs even when the menu is already visible so
		// that results stay in sync with what the user is typing and the menu
		// closes automatically when nothing matches anymore.
		if m.autoTriggerEnabled && m.editor.IsInsertMode() && !skipNormalKeyHandling {
			shouldTrigger := false

			if keyEvent.Rune >= 32 && keyEvent.Rune < 127 {
				// Approximate the new TextBeforeCursor to compare against the
				// dismissed-word guard set when the user pressed Escape.
				newPrefix := m.completionContext.TextBeforeCursor + string(keyEvent.Rune)
				if newPrefix != m.completionDismissedWord {
					m.completionDismissedWord = ""
					shouldTrigger = true
				}
				// else: same prefix the user dismissed — skip but don't break.
			} else if keyEvent.Key == core.KeyBackspace {
				// Deleting always changes the prefix, so clear the dismissed guard
				// and re-trigger so the menu updates or closes when empty.
				m.completionDismissedWord = ""
				shouldTrigger = true
			}

			if shouldTrigger {
				triggerChar := string(keyEvent.Rune)
				timestamp := time.Now()
				m.lastCompletionRequest = timestamp

				cmds = append(cmds, tea.Tick(m.completionDebounceTime, func(t time.Time) tea.Msg {
					return CompletionDebounceMsg{
						TriggerChar: triggerChar,
						Timestamp:   timestamp,
					}
				}))
			}
		}

		m.handleContentChange()

		m.cursorVisible = true
		if m.cursorBlinkCancel != nil {
			m.cursorBlinkCancel()
		}

		if m.cursorMode == CursorBlink {
			cmds = append(cmds, m.restartBlinkCycleCmd())
		}

		m.updateVisualTopLine()

	case commandMsg:
		m.message = ""
		m.err = nil
		if m.clearMsgCancel != nil {
			m.clearMsgCancel()
		}

	case clearMsg:
		m.message = ""
		m.err = nil
		m.clearMsgCancel = nil

	case yankedMsg:
		return m, tea.Batch(
			func() tea.Msg {
				return YankMsg(msg)
			},
			m.dispatchClearYankMsg(),
		)

	case clearYankMsg:
		m.clearYankCancel = nil
		// A visual mode entered since the yank owns the selection now.
		if !m.editor.IsVisualMode() && !m.editor.IsVisualLineMode() {
			m.editor.ResetSelection()
		}

	case enterSearchMode:
		if m.clearMsgCancel != nil {
			return m, m.dispatchClearMsg(0)
		}

	case exitSearchMode:

	case cursorBlinkMsg:
		if m.isFocused && m.cursorMode == CursorBlink {
			m.cursorVisible = !m.cursorVisible
			cmds = append(cmds, m.CursorBlink())
		} else {
			m.cursorVisible = m.isFocused
		}

	case resumeBlinkCycleMsg:
		if m.isFocused && m.cursorMode == CursorBlink {
			m.cursorVisible = true
			cmds = append(cmds, m.CursorBlink())
		}

	case writeDoneMsg:
		if msg.editor == m.editor {
			m.editor.FinishWrite(msg.id, msg.err)
			if msg.id == m.runningWrite {
				m.runningWrite, m.writingShown = 0, false
			}
		}

	case writingSlowMsg:
		if msg.editor == m.editor && msg.id == m.runningWrite {
			m.writingShown = true
		}

	case mapTimeoutMsg:
		// Stale tokens are ignored inside the editor, so this is a no-op unless
		// the held keys are still waiting.
		if err := m.editor.TimeoutPendingMapping(msg.token); err != nil {
			cmds = append(cmds, func() tea.Msg {
				return ErrorMsg{ID: err.ID(), Error: err}
			})
		}

	case CompletionDebounceMsg:
		// Only trigger if this is the latest request (no newer typing)
		if msg.Timestamp.Equal(m.lastCompletionRequest) && m.editor.IsInsertMode() {
			m.completionContext = m.editor.TriggerCompletion(core.CompletionTriggerAuto, msg.TriggerChar)
		}

	case CompletionRequestMsg:
		// Nothing to do here: m.completionContext is set at the TriggerCompletion
		// call sites (CompletionDebounceMsg / manual Ctrl+Space), so RequestID is
		// already recorded before the outer model ever sees this message.
		// The outer model is free to return early without calling editor.Update.

	case CompletionResponseMsg:
		// Discard responses that don't match the most-recent request so that
		// rapid typing never surfaces completions for an earlier cursor position.
		if msg.Context.RequestID != m.completionContext.RequestID {
			break
		}
		// The next request only goes out when the debounce fires, so a
		// response can still match after the user typed, moved or left insert
		// mode. Drop it unless the cursor and its line are what it was built from.
		if !m.completionContextCurrent() {
			break
		}
		m.completions = msg.Completions
		m.selectedCompletionIdx = 0
		m.completionWindowStart = 0
		m.completionMenuVisible = len(m.completions) > 0
	}

	// A command run by this message (:w) or a finished write may have left a
	// write to start.
	cmds = append(cmds, m.writeCmd())
	cmds = append(cmds, m.listenForEditorUpdate())

	var viewportCmd tea.Cmd
	m.viewport, viewportCmd = m.viewport.Update(msg)

	cmds = append(cmds, viewportCmd)

	// Note: calculateVisualMetrics() is called in handleContentChange() for KeyMsg events
	// Other message types don't modify buffer content, so no recalculation needed.
	// Rendering always uses the cached visual layout from the last calculation.
	m.renderVisibleSlice()

	return m, tea.Batch(cmds...)
}

func (m Model) View() string {
	state := m.editor.GetState()

	content := m.viewport.View()

	// Overlay completion menu if visible
	if m.completionMenuVisible && len(m.completions) > 0 {
		content = m.renderWithCompletionMenu(content)
	}

	rows := m.bottomRows()
	if rows == 0 {
		return content
	}

	statusLine := m.getStatusLine()
	paddingWidth := m.width - lipgloss.Width(statusLine)
	if paddingWidth > 0 {
		statusLine += m.theme.StatusLineStyle.Render(strings.Repeat(" ", paddingWidth))
	}

	commandLine, active := m.getCommandLine(state)

	var bottom string
	switch {
	case rows == 2:
		bottom = lipgloss.JoinVertical(lipgloss.Left, statusLine, commandLine)
	case m.showStatusLine && !active:
		// One row, shared by both: the status line holds it until the
		// command line has something to show.
		bottom = statusLine
	default:
		bottom = commandLine
	}

	return lipgloss.JoinVertical(lipgloss.Left, content, bottom)
}

// getCommandLine renders the command line at full width, and reports whether
// it has anything worth taking over a shared row for. Pending normal-mode keys
// (a count, or an operator waiting for its motion) don't count: they're too
// brief to be worth hiding the status line for.
func (m Model) getCommandLine(state core.State) (string, bool) {
	var commandLine string
	var active bool
	padStyle := m.theme.CommandLineStyle
	switch {
	case state.Mode == core.SearchMode && state.CommandCursor >= 0:
		styles := editedCommandLineStyles(m.theme, true)
		commandLine = m.renderEditedCommandLine(state.CommandLine, state.CommandCursor, styles)
		active = true
		// Carry the query's background to the end of the row, so a theme
		// that gives the search text a background of its own gets a whole
		// search bar rather than a patch behind the text.
		padStyle = padStyle.Background(styles.text.GetBackground())
	case m.err != nil:
		commandLine = m.theme.ErrorStyle.
			Background(m.theme.CommandLineStyle.GetBackground()).
			Render(m.err.Error())
		active = true
	case m.message != "":
		commandLine = m.theme.MessageStyle.
			Background(m.theme.CommandLineStyle.GetBackground()).
			Render(m.message)
		active = true
	case state.Mode == core.CommandMode && state.CommandCursor >= 0:
		commandLine = m.renderEditedCommandLine(state.CommandLine, state.CommandCursor, editedCommandLineStyles(m.theme, false))
		active = true
	case m.writingShown:
		commandLine = m.theme.MessageStyle.
			Background(m.theme.CommandLineStyle.GetBackground()).
			Render("writing…")
		active = true
	default:
		text := state.CommandLine
		if text == "" {
			// Pending keys cover the last search, as Vim's showcmd.
			text = state.SearchEcho
		}
		commandLine = m.theme.CommandLineStyle.Render(text)
		active = state.Mode == core.CommandMode
	}

	paddingWidth := m.width - lipgloss.Width(commandLine)
	if paddingWidth > 0 {
		commandLine += padStyle.Render(strings.Repeat(" ", paddingWidth))
	}

	return commandLine, active
}

// renderEditedCommandLine draws a command line being edited: its first rune
// (the ':', '/' or '?' prompt) in the prompt style, the rest in the text
// style, and the cursor as a reverse-video cell (a blank one past the end of
// the text). When the text is wider than the row, it scrolls just far enough
// left to keep the cursor in view, the prompt first.
func (m Model) renderEditedCommandLine(text string, cursor int, styles commandLineStyles) string {
	runes := []rune(text)
	cursor = min(max(cursor, 0), len(runes))

	under := " "
	after := runes[cursor:]
	if cursor < len(runes) {
		under = string(runes[cursor])
		after = runes[cursor+1:]
	}

	start := 0
	for start < cursor && ansi.StringWidth(string(runes[start:cursor]))+ansi.StringWidth(under) > m.width {
		start++
	}
	before := runes[start:cursor]
	beforeWidth := ansi.StringWidth(string(before))

	var line string
	if start == 0 && len(before) > 0 {
		line = styles.prompt.Render(string(before[:1]))
		before = before[1:]
	}
	if len(before) > 0 {
		line += styles.text.Render(string(before))
	}
	line += styles.cursor.Reverse(true).Render(under)
	if room := m.width - beforeWidth - ansi.StringWidth(under); room > 0 && len(after) > 0 {
		line += styles.text.Render(ansi.Truncate(string(after), room, ""))
	}
	return line
}

func (m *Model) getStatusLine() string {
	if !m.showStatusLine {
		return ""
	}

	state := m.editor.GetState()
	cursor := m.editor.GetBuffer().GetCursor()

	if m.StatusLineFunc != nil {
		return m.StatusLineFunc(StatusLineContext{
			State:  state,
			Cursor: cursor,
			Width:  m.width,
			Theme:  m.theme,
		})
	}

	var statusLine string
	switch state.Mode {
	case core.NormalMode:
		statusLine = m.theme.NormalModeStyle.Render(" NORMAL ")
	case core.InsertMode:
		statusLine = m.theme.InsertModeStyle.Render(" INSERT ")
	case core.VisualMode:
		statusLine = m.theme.VisualModeStyle.Render(" VISUAL ")
	case core.VisualLineMode:
		statusLine = m.theme.VisualModeStyle.Render(" VISUAL LINE ")
	case core.CommandMode:
		statusLine = m.theme.CommandModeStyle.Render(" COMMAND ")
	case core.SearchMode:
		statusLine = m.theme.SearchModeStyle.Render(" SEARCH ")
	}

	cursorInfo := fmt.Sprintf("%d/%d ", cursor.Position.Row+1, cursor.Position.Col+1)

	width := m.width - (lipgloss.Width(cursorInfo) + lipgloss.Width(statusLine))
	gap := strings.Repeat(" ", max(0, width))

	statusLine += m.theme.StatusLineStyle.Render(
		gap + cursorInfo,
	)

	return statusLine
}

// SetMaxHistory sets how many changes can be undone, like Vim's 'undolevels'.
// If set to 0, no history will be kept.
// The default value is 1000.
// Once the limit is reached, making a change drops the oldest one.
// Each change stores only the text it replaced, so memory grows with the
// size of the edits rather than of the buffer.
func (m *Model) SetMaxHistory(max uint32) {
	m.editor.SetMaxHistory(max)
}

func (m *Model) listenForEditorUpdate() tea.Cmd {
	editorChan := m.editor.GetUpdateSignalChan()
	listening := m.listening
	return func() tea.Msg {
		// Update re-arms the listener on every message; without this guard
		// each command would leave another goroutine blocked on the channel.
		// The check runs when the command runs, not when it is built, so a
		// host that drops a command never leaves the flag stuck. Signals sent
		// while none is listening wait in the channel's buffer.
		if !listening.CompareAndSwap(false, true) {
			return nil
		}
		signal := <-editorChan
		listening.Store(false)

		switch signal := signal.(type) {
		case core.CommandSignal:
			return commandMsg{}

		case core.ErrorSignal:
			id, err := signal.Value()
			return ErrorMsg{ID: id, Error: err}

		case core.YankSignal:
			content := signal.Value()
			return yankedMsg{
				Content: content,
			}

		case core.PasteSignal:
			content := signal.Value()
			return PasteMsg{Content: content}

		case core.SaveSignal:
			path, content := signal.Value()
			return SaveMsg{Path: path, Content: content}

		case core.EnterCommandModeSignal:
			return clearMsg{}

		case core.QuitSignal:
			return QuitMsg{}

		case core.OpenSignal:
			return OpenMsg{Target: signal.Value()}

		case core.RenameSignal:
			return RenameMsg{FileName: signal.Value()}

		case core.DeleteFileSignal:
			return DeleteFileMsg{}

		case core.RelativeNumbersSignal:
			return RelativeNumbersChangeMsg{Enabled: signal.Value()}

		case core.DeleteSignal:
			return DeleteMsg{Content: signal.Value()}

		case core.UndoSignal:
			return UndoMsg{Edits: signal.Value()}

		case core.RedoSignal:
			return RedoMsg{Edits: signal.Value()}

		case core.UndoLineSignal:
			return UndoLineMsg{Edits: signal.Value()}

		case core.EnterSearchModeSignal:
			return enterSearchMode{}

		case core.ExitSearchModeSignal:
			return exitSearchMode{}

		case core.SearchResultsSignal:
			return SearchResultsMsg{Positions: signal.Value()}

		case core.CompletionRequestSignal:
			return CompletionRequestMsg{Context: signal.Context()}

		case core.CompletionResponseSignal:
			completions, ctx := signal.Value()
			return CompletionResponseMsg{Completions: completions, Context: ctx}
		}

		return nil
	}
}

// Convert Bubbletea key to core.Key
func convertBubbleKey(msg tea.KeyMsg) core.KeyEvent {
	k := msg.Key()
	result := core.KeyEvent{}

	if k.Text != "" {
		result.Rune, _ = utf8.DecodeRuneInString(k.Text)
	}

	if k.Mod&tea.ModAlt != 0 {
		result.Modifiers |= core.ModAlt
	}

	if k.Mod&tea.ModCtrl != 0 {
		result.Modifiers |= core.ModCtrl
	}

	// Shift only matters on keys that don't type text (<S-Left>); on text
	// keys it is already in the character ('A'), which is how key notation
	// spells it too.
	if k.Mod&tea.ModShift != 0 && k.Text == "" {
		result.Modifiers |= core.ModShift
	}

	switch k.Code {
	case tea.KeyEnter:
		result.Key = core.KeyEnter
	case tea.KeySpace:
		result.Key = core.KeySpace
		result.Rune = ' '
	case tea.KeyEscape:
		result.Key = core.KeyEscape
	case tea.KeyBackspace:
		result.Key = core.KeyBackspace
	case tea.KeyTab:
		result.Key = core.KeyTab
		result.Rune = '\t'
	case tea.KeyUp:
		result.Key = core.KeyUp
	case tea.KeyDown:
		result.Key = core.KeyDown
	case tea.KeyLeft:
		result.Key = core.KeyLeft
	case tea.KeyRight:
		result.Key = core.KeyRight
	case tea.KeyHome:
		result.Key = core.KeyHome
	case tea.KeyEnd:
		result.Key = core.KeyEnd
	case tea.KeyDelete:
		result.Key = core.KeyDelete
	case tea.KeyPgUp:
		result.Key = core.KeyPageUp
	case tea.KeyPgDown:
		result.Key = core.KeyPageDown
	default:
		// Ctrl+<letter> arrives with an empty Text, so Rune is still unset here.
		// Record the letter itself rather than mapping a fixed handful of
		// combinations onto dedicated key codes — that kept Ctrl+R (and every
		// other combination) unrepresentable.
		if k.Mod&tea.ModCtrl != 0 && unicode.IsLetter(rune(k.Code)) {
			result.Rune = unicode.ToLower(rune(k.Code))
		}
	}

	return result
}

// CursorBlink is the main command for the blinking cursor effect (toggling visibility)
func (m *Model) CursorBlink() tea.Cmd {
	if m.cursorMode != CursorBlink || !m.isFocused {
		m.cursorVisible = m.isFocused
		return nil
	}

	if m.cursorBlinkCancel != nil {
		m.cursorBlinkCancel()
	}

	ctx, cancel := context.WithTimeout(context.Background(), cursorBlinkInterval)
	m.cursorBlinkCancel = cancel

	return func() tea.Msg {
		defer cancel()
		<-ctx.Done()
		if ctx.Err() == context.DeadlineExceeded {
			return cursorBlinkMsg{}
		}
		return cursorBlinkCanceledMsg{}
	}
}

// restartBlinkCycleCmd is used after user activity to delay the resumption of blinking.
func (m *Model) restartBlinkCycleCmd() tea.Cmd {
	if m.cursorMode != CursorBlink || !m.isFocused {
		m.cursorVisible = m.isFocused
		return nil
	}

	return tea.Tick(cursorActivityResetDelay, func(t time.Time) tea.Msg {
		return resumeBlinkCycleMsg{}
	})
}

// completionContextCurrent reports whether the editor is still in insert mode
// with the cursor and its line as they were when m.completionContext was built.
func (m Model) completionContextCurrent() bool {
	if !m.editor.IsInsertMode() {
		return false
	}
	buf := m.editor.GetBuffer()
	pos := buf.GetCursor().Position
	return pos == m.completionContext.Position &&
		string(buf.GetLineRunes(pos.Row)) == m.completionContext.CurrentLine
}

// insertCompletion inserts the selected completion into the buffer
func (m *Model) insertCompletion() tea.Cmd {
	if !m.completionMenuVisible || len(m.completions) == 0 {
		return nil
	}

	completion := m.completions[m.selectedCompletionIdx]

	if err := m.editor.InsertCompletion(completion); err != nil {
		m.completionMenuVisible = false
		m.completions = nil
		m.selectedCompletionIdx = 0
		m.completionWindowStart = 0
		return func() tea.Msg {
			return ErrorMsg{ID: core.ErrInvalidPositionId, Error: err}
		}
	}

	m.completionMenuVisible = false
	m.completions = nil
	m.selectedCompletionIdx = 0
	m.completionWindowStart = 0

	return nil
}
