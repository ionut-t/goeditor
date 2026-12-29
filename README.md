# GoEditor

A feature-rich, Vim-inspired text editor library for Go, built on [Bubble Tea](https://github.com/charmbracelet/bubbletea).

![goeditor demo](assets/demo.gif)

## Features

- **Multiple editing modes**: Normal, Insert, Visual, Visual Line, and Command modes
- **Vim-style keybindings**: Move around and edit with familiar Vim commands
- **Unicode support**: Handles international characters and emojis
- **Undo/Redo**: Step back and forth through your editing history, including Vim's line-wise `U`
- **Key mapping**: Vim-compatible `:map` family plus a Go API for remapping any key
- **Search functionality**: Find text within your document
- **Clipboard integration**: Yank, delete and put through the system clipboard, with Vim's register rules (see [Clipboard and registers](#clipboard-and-registers))
- **Line wrapping**: Automatic word-wrap for long lines
- **Custom Themes**: Customizable color schemes and styles with [Lip Gloss](https://github.com/charmbracelet/lipgloss)
- **Line numbers**: Optional absolute or relative line numbering
- **Syntax highlighting**: Automatic highlighting for various languages (Go, Python, Markdown, etc.)
- **Customizable word highlighting**: Highlight specific words with custom styles
- **Status line**: Shows current mode and cursor position
- **Responsive**: Adapts to terminal size changes
- **Cursor modes**: Blinking or steady cursor with mode-specific styling
- **Focus/Blur**: Programmatic focus management
- **Placeholder text**: Display helpful text when the buffer is empty
- **Completion menu**: Pluggable autocompletion with a scrollable, keyboard-navigable suggestion menu

## Installation

```bash
go get github.com/ionut-t/goeditor
```

## Quick Start

```go
package main

import (
    "log"

    tea "charm.land/bubbletea/v2"
    "github.com/ionut-t/goeditor"
)

type model struct {
    editor goeditor.Model
}

func (m model) Init() tea.Cmd {
    return m.editor.Init()
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case tea.WindowSizeMsg:
        m.editor.SetSize(msg.Width, msg.Height)

    case tea.KeyPressMsg:
        if msg.String() == "ctrl+c" {
            return m, tea.Quit
        }

    case goeditor.QuitMsg: // :q
        return m, tea.Quit
    }

    var cmd tea.Cmd
    m.editor, cmd = m.editor.Update(msg)
    return m, cmd
}

func (m model) View() tea.View {
    v := tea.NewView(m.editor.View())
    v.AltScreen = true
    return v
}

func main() {
    editor := goeditor.New(80, 24)
    editor.SetContent("Hello, World!\nWelcome to GoEditor.")
    editor.Focus()

    if _, err := tea.NewProgram(model{editor: editor}).Run(); err != nil {
        log.Fatal(err)
    }
}
```

## Configuration

```go
// Disable Vim mode for a simpler editing experience
m.DisableVimMode(true)

// Show relative line numbers
m.ShowRelativeLineNumbers(true)

// Hide line numbers entirely
m.HideLineNumbers(true)

// Let h, l and the arrow keys move to the previous/next line at a line
// boundary, like Vim's `:set whichwrap+=<,>,[,],h,l` (off by default)
m.SetMoveAcrossLines(true)

// Set placeholder text
m.SetPlaceholder("Start typing...")

// Set language for syntax highlighting
m.SetLanguage("go", "catppuccin-mocha")

// Highlight specific words
highlights := map[string]lipgloss.Style{
    "TODO":  lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Bold(true),
    "FIXME": lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true),
    "NOTE":  lipgloss.NewStyle().Foreground(lipgloss.Color("33")).Bold(true),
}
m.SetHighlightedWords(highlights)

// Set cursor to blink
m.SetCursorMode(goeditor.CursorBlink)

// Custom theme
theme := goeditor.Theme{
    NormalModeStyle: lipgloss.NewStyle().Background(lipgloss.Color("22")),
    InsertModeStyle: lipgloss.NewStyle().Background(lipgloss.Color("28")),
    SelectionStyle:  lipgloss.NewStyle().Background(lipgloss.Color("240")),
    // ... customize other styles
}
m.WithTheme(theme)
```

### Light and dark terminals

The default theme comes in a dark and a light variant. The editor never asks
the terminal for its background colour, because the query blocks and competes
with Bubble Tea for input, so it uses the dark variant unless told otherwise.

If you already know the background, pass it when creating the editor:

```go
m := goeditor.New(80, 24, goeditor.WithDarkBackground(false))
```

Otherwise let Bubble Tea ask the terminal and switch themes when it answers:

```go
func (m model) Init() tea.Cmd {
    return tea.RequestBackgroundColor
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case tea.BackgroundColorMsg:
        m.editor.WithTheme(goeditor.DefaultTheme(msg.IsDark()))
    }
    // ...
}
```

### Clipboard and registers

The clipboard is the unnamed register, as with Vim's `clipboard=unnamedplus`: every yank, delete and change (`yy`, `dd`, `x`, `cw`, visual `d`, …) writes it, and `p` / `P` read it, so text copied in another app comes back with the next `p`. There is no `"x` prefix for other registers yet.

```go
// Default: the system clipboard, through github.com/atotto/clipboard
m := goeditor.New(80, 24)

// Another clipboard, such as an OSC 52 one for SSH sessions
m = goeditor.New(80, 24, goeditor.WithClipboard(osc52Clipboard))

// No clipboard: the system clipboard is left alone and the registers stay in
// the editor; p puts the last yank or delete, as Vim does with an empty
// 'clipboard'
m = goeditor.New(80, 24, goeditor.WithClipboard(nil))
```

Text the editor wrote to the clipboard keeps its type when it is read back, so `v$y` stays charwise; other text is put as whole lines when it ends in a line break. When the clipboard can't be written, a yank returns the error from the key, with ID `core.ErrFailedToYankId` (`core.ErrCopyFailedId` for visual `y`). A delete or change still happens; the error comes as an `ErrorMsg` (core: an `ErrorSignal`) with ID `core.ErrFailedToYankId`. With no clipboard, `p` before anything was yanked or deleted fails with ID `core.ErrFailedToPasteId` and an error that matches `core.ErrNothingInRegister` (Vim's E353).

## Vim Keybindings

### Normal Mode

- **Movement**: `h`, `j`, `k`, `l` or arrow keys. As with Vim's default `'whichwrap'`, only `<BS>` and `<Space>` cross line boundaries; `SetMoveAcrossLines(true)` makes `h`, `l` and the arrow keys cross them too
- **Word movement**: `w`, `b`, `e`, `ge` and WORD variants `W`, `B`, `E`, `gE`
- **Line movement**: `0` (start), `$` (end), `^` (first non-blank)
- **Document movement**: `gg` (first line), `G` (last line), `{` / `}` (paragraph), `%` (matching bracket)
- **Scrolling**: `Ctrl+D` / `Ctrl+U` (half a page; a count sets the amount), `zz` / `zt` / `zb` (cursor line to middle / top / bottom), `z.` / `z<CR>` / `z-` (same, cursor to first non-blank)
- **Character search**: `f`, `F`, `t`, `T`, repeated with `;` / `,`
- **Operators**: `d` (delete), `y` (yank), `c` (change) — combined with the motions above, counts (`d2w`, `3dd`), and text objects (`iw`, `aw`, `iW`, `aW`, `ip`, `i(`, `i"`, …)
- **Editing**: `x` / `X` (delete char), `s` / `S` (substitute), `r` (replace char), `J` (join lines), `D` / `C` (delete/change to end of line), `~`, `gu` / `gU` / `g~` (case)
- **Mode switching**: `i`, `I`, `a`, `A`, `o`, `O` (insert), `v` (visual), `V` (visual line), `:` (command), `/` / `?` (search)
- **Search**: `/` / `?` (forward / backward), `n` / `N` (next / previous match), `*` / `#` (the word under the cursor, or the next word on the line). An empty `/` or `?` repeats the last search in that direction. When a search finds nothing, or there is nothing to search for, the editor sends an `ErrorMsg` (`ErrPatternNotFound`, or `ErrSearchHitBottom` / `ErrSearchHitTop` with wrapping off; `ErrNoPreviousPattern`, `ErrNoStringUnderCursor`)
- **Undo/Redo**: `u` (undo), `Ctrl+R` (redo), `U` (undo all recent changes on the last-changed line)
- **Repeat**: `.` repeats the last change, including the text typed in its insert (a cursor key in insert mode starts a new change, as in Vim); a count replaces the change's count (`3.`). A change made from visual mode repeats on the same amount of text from the cursor. Changes made through command-line or search mode are not repeated yet
- **Insert counts**: `3ix<Esc>`, and likewise `a`, `I`, `A`, `o`, `O`, insert the text three times. A count that would add more than 10 million characters is refused with `ErrTextTooLong`, since a key handler can't be interrupted the way Vim's Ctrl-C stops a long insert
- **Copy/Paste**: `y` (yank), `p` / `P` (put) (see [Clipboard and registers](#clipboard-and-registers))
- **Open**: `gx` sends an `OpenMsg` with the URL or file name under the cursor, picked as Vim does (see [Handling Editor Events](#handling-editor-events))

### Insert Mode

- Type normally to insert text
- `Esc` to return to Normal mode
- `Backspace` to delete characters
- Arrow keys for navigation
- `Ctrl+Space` to manually trigger autocompletion
- `Ctrl+N` / `Ctrl+P` or `Down` / `Up` to navigate suggestions
- `Ctrl+Y`, `Enter` or `Tab` to accept the selected suggestion
- `Ctrl+E` / `Esc` to dismiss the completion menu

### Visual Mode

- Select text character by character
- `d` or `x` to delete selection
- `y` to copy selection
- `p` to replace the selection with the register, which then holds the replaced text; `P` does the same and keeps the register as it was
- `o` or `O` to move to the other end of the selection
- `gx` to open the selected text
- `Esc` to cancel selection

### Command Mode

- `:w` - Save file
- `:q` - Quit
- `:wq` - Save and quit (stays open if the write fails)
- `:x` - Save if modified, then quit
- `:q!` - Force quit without saving
- `:set rnu` - Enable relative line numbers
- `:set nornu` - Disable relative line numbers
- `:set mapleader=,` - Set the `<leader>` key used by mappings
- `:map`, `:nmap`, `:vmap`, `:imap`, `:omap` and their `noremap` / `unmap` / `mapclear` variants - see [Key Mapping](#key-mapping)
- `:set history=200` - How many entries each command-line history keeps (Vim's default, 200; `0` keeps none)

The `:` line and the `/` / `?` search lines open empty and keep separate histories, as in Vim: `Up` / `Down` bring back earlier entries that start with what is typed before the cursor, and `Shift+Up` / `Shift+Down`, `PageUp` / `PageDown` and `Ctrl+P` / `Ctrl+N` walk every entry. Lines are added when they are run or abandoned with `Esc`, and `*` / `#` add their pattern. The history lives only as long as the editor; to keep it between sessions, save it with `model.CommandLineHistory(core.CommandHistory)` (and `core.SearchHistory`) when the host quits and restore it with `model.SetCommandLineHistory` (both oldest entry first). `model.SetCommandLineHistorySize` sets the size, as `:set history` does.

## Key Mapping

Keys are remapped the way Vim does it: a key sequence is replaced by another key
sequence, which is then re-fed through the editor. That means the right-hand side
can be any command, not just a single action — `:nmap Y y$` works because `y$`
re-enters the parser as if typed.

```
:nmap U <C-r>        " map U as redo (it is undo-line by default)
:imap jk <Esc>       " leave insert mode with jk
:nnoremap Y y$       " yank to end of line
:nnoremap <Space> dw " map a named key
:nnoremap x <Nop>    " disable a key
:nunmap x            " put x back
:nmapclear           " drop every normal-mode mapping

:set mapleader=,     " set <leader> before the mappings that use it
:nnoremap <leader>d dd
```

The same table is available programmatically, which is usually how a library
consumer configures it:

```go
m := goeditor.New(80, 24)

m.Map(core.MapNormal, "U", "<C-r>", true)
m.Map(core.MapInsert, "jk", "<Esc>", true)
m.Map(core.MapNormal, "<leader>d", "dd", true)

m.SetMapLeader(",")                 // <leader> is "\" by default
m.Unmap(core.MapNormal, "U")
m.Mappings(core.MapNormal)          // inspect what is registered
```

**Modes** are selected with `core.MapNormal`, `core.MapVisual` (both visual and
visual-line mode), `core.MapInsert`, `core.MapOperatorPending` (while `d`/`y`/`c`
waits for a motion), or `core.MapAll`. As in Vim, `core.MapAll` and an unprefixed
`:map` cover normal, visual and operator-pending — but not insert.

**Recursion** follows Vim: `:map` re-resolves the replacement against the other
mappings, `:noremap` (and `noremap: true`) delivers it verbatim. Mutually
recursive mappings are stopped rather than hanging.

**Notation** accepts `<C-x>`, `<A-x>` / `<M-x>`, `<S-x>` (combinable as
`<C-A-x>`), `<Esc>`, `<CR>` / `<Enter>`, `<Tab>`, `<Space>`, `<BS>`, `<Del>`,
`<Insert>`, the arrow keys, `<Home>` / `<End>`, `<PageUp>` / `<PageDown>`,
`<leader>`, `<lt>` for a literal `<`, and `<Nop>` to disable a key.

**`<leader>`** defaults to `\` and is changed with `:set mapleader=,` or
`SetMapLeader(",")`. It may expand to a multi-key sequence, so `SetMapLeader("gs")`
makes `<leader>x` mean `gsx`. As in Vim, `<leader>` is substituted when the
mapping is _defined_, not when it is pressed — so set it before the mappings that
use it, and changing it later leaves existing mappings alone.

**Ambiguous mappings** are resolved by `'timeoutlen'`, as in Vim. With both
`,d` and `,dd` mapped, typing `,d` waits one second for the key that would make
it `,dd`, then runs `,d` on its own:

```vim
:set timeoutlen=500  " milliseconds; 0 resolves immediately
:set notimeout       " or wait indefinitely for the deciding key
```

```go
m.SetMapTimeoutLen(500 * time.Millisecond)
m.SetMapTimeout(false)
```

The timer is driven by the Bubble Tea model, so it works out of the box in
`goeditor.Model`. Consumers driving `core.Editor` directly need to run it
themselves: after each `HandleKey`, call `PendingMapTimeout()` and, when it
reports a timer is due, pass the token it returned to `TimeoutPendingMapping`
once the timer fires. Stale tokens are ignored, so a timer that fires after the
keys were resolved does nothing.

There is **no `:cmap`**: command-line and search input are not mapped.

Mappings never rewrite the character argument of `r`, `f`, `F`, `t` or `T` — that
is data, not a command, exactly as in Vim.

## API Reference

### Editor Model Methods

```go
// Content Management
SetContent(content string)
SetBytes(content []byte)
AppendBytes(p []byte) // add arriving text's whole lines at the end; cursor, view, undo, HasChanges untouched
FlushAppend()         // add a held partial line (at EOF)
GetCurrentContent() string
GetSavedContent() string
HasChanges() bool
IsEmpty() bool
SetWriteFunc(f core.WriteFunc) // how :w/:wq/:x write; required to write (see Writing Files)
Writing() bool                 // a write is queued or running

// Mode Control
SetNormalMode()
SetInsertMode()
SetVisualMode()
SetCommandMode()
DisableVimMode(disable bool)
CommandPending() bool // a count, operator, g/z, f/t/r argument or mapping is part way typed

// Display Options
HideLineNumbers(hide bool)
ShowRelativeLineNumbers(show bool)
ShowTildeIndicator(show bool)
HideStatusLine(hide bool)
SetCommandLineHeight(height int) // 0 shares the status line's row

// Cursor Control
SetMoveAcrossLines(enabled bool) // h, l and arrows cross line boundaries
SetCursorPosition(row, col int) error
SetCursorPositionEnd() error
SetCursorMode(mode CursorMode)

// Key Mapping
Map(modes core.MapMode, lhs, rhs string, noremap bool) error
Unmap(modes core.MapMode, lhs string) error
ClearMappings(modes core.MapMode)
Mappings(mode core.MapMode) []core.Mapping
SetMapLeader(leader string)

// Styling
WithTheme(theme Theme) // e.g. DefaultTheme(isDark)
SetHighlightedWords(words map[string]lipgloss.Style)
SetPlaceholder(placeholder string)

// Focus Management
Focus()
Blur()
IsFocused() bool

// Completion
SetCompletions(completions []core.Completion, context core.CompletionContext)
WithCompletionAutoTrigger(enabled bool)
WithCompletionDebounce(duration time.Duration)
SetCompletionMenuMaxVisibleItems(max int)
```

### Writing Files

`:w`, `:wq` and `:x` write through a function the host sets: to a file, a database, an API, a field in memory. Without one they fail with "cannot write this buffer" and the buffer stays modified; everything else works as usual.

The function runs inside the command and may use host state. A quick write is done right there, returning no job:

```go
m.SetWriteFunc(func(path *string, content string) (core.WriteJob, error) {
    name := currentFile
    if path != nil { // the text typed after :w, or nil
        name = *path
    }
    return nil, os.WriteFile(name, []byte(content), 0o644)
})
```

A write slow enough to freeze the screen (a network call) returns a job instead. The editor runs it in a `tea.Cmd`, so typing goes on, and shows `writing…` if it takes a while:

```go
m.SetWriteFunc(func(_ *string, content string) (core.WriteJob, error) {
    id := currentDocID // read host state here, not in the job
    return func(ctx context.Context) error {
        ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
        defer cancel()
        return api.Save(ctx, id, content)
    }, nil
})
```

- The buffer counts as saved only once the write succeeded, and only the text written: anything typed during a job stays modified. `SaveMsg` follows.
- A failure (or a panic in a job) comes back as an `ErrorMsg` with `core.ErrFailedToSaveId`; the buffer stays modified, so `:q` refuses to quit and `:wq`/`:x` stay open, as in Vim.
- Jobs run one at a time, in order. `:wq`, `:x` and `:q` wait for pending jobs before quitting; `:q!` quits at once and cancels the running job's context.
- Neither the function nor a job may call the editor, and a job runs on another goroutine: it uses only what the function captured. Its result reaches the editor through `Update`, so pass every message on to it.
- Use one style per target: a write done in the function while an older job to the same target still runs can be overwritten by that job.

### Handling Editor Events

Handle events in your Bubble Tea `Update` method, and pass every message on to the editor:

```go
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    var cmds []tea.Cmd

    switch msg := msg.(type) {
    case goeditor.SaveMsg:
        // msg.Content is already written (see Writing Files): update your
        // own state, e.g. the file name from msg.Path.

    case goeditor.QuitMsg:
        return m, tea.Quit

    case goeditor.OpenMsg:
        // gx: the editor opens nothing itself. OpenWithSystem uses the
        // system's default handler (open, xdg-open, …), which can also start
        // other apps or local programs: check msg.Target first if the
        // buffer may hold untrusted text.
        if err := goeditor.OpenWithSystem(msg.Target); err != nil {
            cmds = append(cmds, m.editor.DispatchError(err, 3*time.Second))
        }

    case goeditor.YankMsg:
        cmds = append(cmds, m.editor.DispatchMessage(fmt.Sprintf("%d bytes yanked", len(msg.Content)), 3*time.Second))

    case goeditor.DeleteMsg:
        cmds = append(cmds, m.editor.DispatchMessage(fmt.Sprintf("%d bytes deleted", len(msg.Content)), 3*time.Second))

    case goeditor.ErrorMsg:
        cmds = append(cmds, m.editor.DispatchError(msg.Error, 3*time.Second))
    }

    var cmd tea.Cmd
    m.editor, cmd = m.editor.Update(msg)
    cmds = append(cmds, cmd)

    return m, tea.Batch(cmds...)
}
```

## Autocompletion

GoEditor does not fetch completions itself. When the user triggers completion, it dispatches a `CompletionRequestMsg` and expects the host application to answer with a `CompletionResponseMsg` carrying the same context. Pass that message on to the editor's `Update`, which opens the menu.

```go
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {

    case goeditor.CompletionRequestMsg:
        ctx := msg.Context
        return m, func() tea.Msg {
            completions := fetchCompletions(ctx) // your completion source
            return goeditor.CompletionResponseMsg{
                Completions: completions,
                Context:     ctx,
            }
        }
    }

    // Every other message, CompletionResponseMsg included, goes to the editor.
    var cmd tea.Cmd
    m.editor, cmd = m.editor.Update(msg)
    return m, cmd
}
```

If you already have the completions, call `m.editor.SetCompletions(completions, msg.Context)` in the `CompletionRequestMsg` case instead of returning a command, and still pass the request on to the editor's `Update`, which is what picks the completions up. Don't call `SetCompletions` for a `CompletionResponseMsg`: it sends that same message, so the two would loop.

Enable auto-trigger (fires as you type ASCII characters or press Backspace in Insert mode):

```go
m.WithCompletionAutoTrigger(true)
m.WithCompletionDebounce(150 * time.Millisecond) // optional debounce
```

## Core Package

The `core` package is the editor engine. It has no UI dependencies, so you can use it on its own:

```go
import "github.com/ionut-t/goeditor/core"

// Implement core.Clipboard interface
type clipboardImpl struct{}

func (c *clipboardImpl) Write(text string) error { ... }
func (c *clipboardImpl) Read() (string, error)   { ... }

ed := core.New(&clipboardImpl{}) // or core.New(nil) to keep the registers in the editor
ed.SetContent([]byte("Hello, World!"))
ed.HandleKey(core.KeyEvent{Rune: 'i'})

content := ed.GetBuffer().GetCurrentContent()
```

## Examples

See [examples/basic](examples/basic/main.go), [examples/completion](examples/completion/main.go) and [examples/layout](examples/layout/main.go), which toggles the status line and command line rows at runtime.

## Contributing

Bug reports and pull requests are welcome, especially from people who use goeditor in their own programs. Open an issue first, and read [CONTRIBUTING.md](CONTRIBUTING.md) before you open a pull request. Using AI to write code is fine, as long as you say so.

## Acknowledgements

- [Bubble Tea](https://github.com/charmbracelet/bubbletea): A TUI framework for Go.
- [Chroma](https://github.com/alecthomas/chroma): A general purpose syntax highlighter in pure Go.
- [Lip Gloss](https://github.com/charmbracelet/lipgloss): Style definitions for terminal layouts.
- [atotto/clipboard](https://github.com/atotto/clipboard): A cross-platform clipboard package for Go.

## License

[MIT](LICENSE)
