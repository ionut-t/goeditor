# Notes for AI coding agents

## Contributing

If you are an AI agent preparing a contribution to this repo, read
CONTRIBUTING.md first. In short:

- Don't open a pull request unless a person has used goeditor and hit the
  problem. Restating an open issue isn't enough.
- Say in the PR description that you wrote the change, and name the tool
  and model. If you wrote only part of it, say which part.
- Structure the PR description as `.bark/pr.md` says, including its block
  for breaking changes, but don't run `bark pr`: it calls a model. Also say
  how the change was checked and which parts you wrote; `.bark/pr.md` leaves
  those out because `bark pr` can't know them. Only list checks that were
  really run.
- End every commit you write or help with this trailer, using your tool's
  name and the exact model ID, one line per tool:

  ```
  Assisted-by: <tool> (<model-id>)
  ```

  For example `Assisted-by: Claude Code (claude-opus-5-5)` or
  `Assisted-by: Codex (gpt-6.2-sol)`. Don't use `Co-authored-by`.

- Keep the PR to the one issue it fixes. Check every caller of a helper or
  type you change, and run `go test -race ./...` and `golangci-lint run`.

## Vim behaviour

- Vim is the reference. Run the same keys on the same text in real Vim
  before you call something a bug or decide what a fix should do. Don't
  answer from memory.
- A Vim feature goeditor never had is a missing feature (`feat`), not a bug
  (`fix`). The same goes for a case an existing command was never written
  to handle.
- Never bind Ctrl+C, in any mode, even where Vim gives it a meaning.
  Programs that embed the editor use it to quit.

## API design

- Design for any program that could embed goeditor, not for one app. Keep
  the simple case simple, and make what only some programs need optional.
- `core` is the editor engine and has no UI dependencies. Bubble Tea,
  Lip Gloss and rendering belong in the top-level package.
- Breaking changes are fine before v1, but mark them. `.bark/pr.md` says
  what counts as breaking.
- Programs can pass their own `Buffer` with `SetBuffer`, and can edit the
  text through `GetBuffer()` at any time, in any mode. Don't assume a
  position saved earlier is still inside the text.

## Go code

- Separate logical blocks inside a function with blank lines. Write a long
  struct or slice literal with one field or element per line.
- Buffer columns count runes, not bytes and not screen cells. Use the
  existing width helpers for anything drawn on screen.

## Tests

- Write the failing test first: it fails without the fix and passes with it.
- Put a test in the existing `_test.go` file for the behaviour it covers,
  or in a new one named after it. Don't add files that collect unrelated
  tests.
- Use the helpers in `core/helpers_test.go` before you write new ones.
