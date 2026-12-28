# Contributing

Bug reports, ideas and pull requests are welcome. Most useful are
contributions from people who use goeditor in their own programs.

## Issues

Open an issue for a bug or an idea before you write code for it.

For a bug in editing, give the starting text, the exact keys you pressed,
what goeditor did and what you expected. If you expected what Vim does, say
which version of Vim or Neovim you compared with, and check it without your
config (`vim -u NONE -N` or `nvim --clean`).

For a bug in the Go API or in rendering, a short program that shows it is
best. The programs in [examples](examples) are a good starting point.

Some Vim features are missing, and a few differences from Vim are on
purpose. Ask in an issue before you work on one.

## Pull requests

- **Show that you used it.** Say how you came across the problem and how
  you checked the fix in a running editor (your own program or one of the
  examples), not only in the tests. A PR that only restates an issue gets
  closed, and so does one from a batch of PRs opened across many repos.
- **Ask first on someone else's issue.** Comment on the issue before you
  start, so two people don't fix the same thing. That includes issues I
  opened myself: I often have the fix under way. If I've said I'm on it,
  please leave it to me.
- **Keep it to one change.** Fix one bug, or a few related bugs in one
  area. Unrelated cleanups belong in a separate PR.
- **Start with a failing test.** It should fail without your fix and pass
  with it. Put tests in the existing `_test.go` file for the behaviour you
  change, or in a new one named after it.
- **Check what else uses the code you change.** Motions, text objects and
  buffer helpers are shared by several modes and operators. Test the
  others too, along with counts, `.` and undo where they apply.
- **Run the checks CI runs:**

  ```sh
  go test -race ./...
  golangci-lint run
  govulncheck ./...
  ```

- **Say if AI wrote any of it.** If an AI tool wrote part of the code,
  the tests or the PR description, name the tool and model in the PR
  description and say which parts it wrote. Also end each commit it
  helped with an `Assisted-by: <tool> (<model-id>)` trailer, one line per
  tool, such as `Assisted-by: Claude Code (claude-opus-5-5)`. Don't use
  `Co-authored-by` for an AI tool. AI help is fine. Not saying so isn't.
- **Use a Conventional Commits title,** such as `fix(core): …` or
  `feat(core): …`, and link the issue with `Fixes #N`.
- **Mark breaking changes.** They're fine before v1, but put a `!` in the
  title (`feat(core)!: …`) and say in the description what breaks and what
  to use instead. Adding a method to `Buffer` is breaking, because programs
  can pass in their own.

I may close a PR that doesn't follow these points. Closing it says nothing
about the problem it reported.
