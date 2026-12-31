# Shared TUI conventions

Applies to `gh-gists`, `gh-repos`, and `gh-stars`. `reference/design.md` in the
farm owns the look, colour roles, layout rules, wording and the traps; this
directory holds only what is particular to these three extensions.

| Topic | Owns |
|---|---|
| [hierarchy.md](hierarchy.md) | Mode hierarchy, the statecharts, and the README key-table contract `just tuimap` enforces |
| [layout.md](layout.md) | The three lists, their columns, details, narrow windows, scrolling and preview caching |
| [interaction.md](interaction.md) | Keys, search, filter and sort cycles, selection, clipboard, edit handoff |
| [modals.md](modals.md) | Confirm dialogs, detail dialogs and help, and the mutation tiers |
| [mouse.md](mouse.md) | Frame zones, click, double click and wheel |

## Product shape

- Each extension is a full-screen alternate-screen viewer: a search field on
  row 0, a table below it, details beside or below, one footer row. Launch from
  bare `gh gists`, `gh repos` or `gh stars`. The only flags are `--version` and
  `--help`; scripted queries belong to `gh` / `gh api`.
- Viewing is the job. Delete and remove are conveniences on the item in front of
  you, never bulk-pruning tools.
- Mutation tiers decide what a key may do. `gh-gists` deletes a gist (or marked
  gists) after a confirm; `gh-stars` deletes a Star List or removes a repo (or
  marked repos) from a list after a confirm; `gh-repos` is strictly read-only.
  Repo-level destructive actions (delete, archive, transfer, visibility) are
  never offered, and `gh-stars` has no unstar action.
- Creating and metadata edits are out of scope. No in-TUI form writes data:
  delegate to `gh` (`gh-gists` `e` runs `gh gist edit`) or github.com.
- `--version` and `--help` print to stdout and exit 0 in any shell. Other
  arguments, and non-terminal stdin or stdout, exit 2 with the `error:` lines.

## Shared surfaces

- Footer: the whole row is painted `Surface`; keys are `Strong(Surface)`, words
  are `Muted(Surface)`, and `? help` is the last hint. Hints are dropped whole
  when space is short. Messages sit at the right end and are never dropped or
  cover a hint; failures are `Danger` and stay 8 s, success stays 3 s.
- Table header: unsorted titles are `Muted(None).Bold(true)`; the sorted title
  is `Strong` with the arrow and matches its column's alignment. Every row of
  a column uses the same style, so filters never move or hide columns.
- Filter button: beside the search field, fixed to the width of the longest
  label; when a filter is on it is filled with `Theme.Badge(ui.None)`.
- Visibility words are sentence case everywhere (`Public`, `Private`,
  `Internal`, `Secret`); rows show only the exceptions, details the full word.

## Terminal lifecycle and Bubble Tea v2

- Use a declarative `View() tea.View`; set `AltScreen = true`,
  `WindowTitle` (`gh gists`, `gh repos`, `gh stars`) and `MouseMode` on every
  view. Draw through `ui.Frame`; clicks look positions up in the same frame.
- First frame waits through `ui.Colors` while the network request is already in
  flight. `TUI_COLORS` gives colours for terminals that do not answer.
- Never write logs or diagnostics to the screen while the program runs; never
  call `os.Exit` from `Update` (quit through `tea.Quit`).
- No blocking I/O in `Update` or `View`; every fetch, clipboard write and
  process launch is a `tea.Cmd`. Keep the last-known-good rows while a refresh
  fails or runs.

## Testing

- Test state and key/mouse dispatch with synthetic `tea.KeyPressMsg`,
  `tea.MouseClickMsg`, `tea.MouseWheelMsg`, `tea.WindowSizeMsg` and
  `tea.PasteMsg`.
- Goldens at `120x30`, `80x24` and `40x20` hold the text; cell-colour tests hold
  the roles (one accent fill, selection spans the row, no faint, no rounded
  corners, `NO_COLOR` drops colour but keeps reverse).
- Assert stripped content for goldens, verify `NO_COLOR`, and test
  CJK/combining-mark truncation and cursor stability across refresh by item ID.
