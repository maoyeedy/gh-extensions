# Shared TUI Conventions

Applies to `gh-gists`, `gh-repos`, and `gh-stars`: the hand-rolled Bubble Tea v2 / Lip Gloss v2 browsers in this monorepo. Each extension's `internal/tui` and keymap are the implementation; `docs/tui/` is the contract.

| Topic | Owns |
|---|---|
| [hierarchy.md](hierarchy.md) | Mode hierarchy: input/display precedence, per-extension statecharts with legend-to-code anchors, and the README key-table contract `just tuimap` enforces |
| [layout.md](layout.md) | Frame, pane geometry, breakpoints/floor, truncation, clutter audit, wording/footer/toasts, ANSI 16-color styles, `NO_COLOR`, highlighting, spinner |
| [interaction.md](interaction.md) | Keymap, reserved/stolen keys, `esc` unwind order, search/filter/sort, selection, clipboard, `tea.ExecProcess` handoff |
| [modals.md](modals.md) | Single-modal pointer, sizing/compositing, destructive confirmations, `?` help overlay |
| [mouse.md](mouse.md) | Cell-motion capture, wheel scrolling (`internal/wheel`), click hit-testing, memoization, synthetic testing |

## Product shape

- All extensions are TUI-only, full-screen alternate-screen two-pane browsers: a fixed-width list on the left, a detail or secondary list pane on the right, one pane focused at a time. Each launches directly via bare `gh gists`, `gh repos`, or `gh stars` -- no subcommands (no `tui` subcommand), no `--help`, and no line-oriented CLI flags (`--list`, `--json`, `--tsv`, `--no-tui`). Scripted or ad-hoc queries belong to `gh` / `gh api`.
- The TUI exists to view a personal collection and act on the item in front of you: filter, preview, copy, open, and occasionally delete. Viewing is the job; delete/remove is a convenience, not a bulk-pruning tool. Hundreds of rows is the performance target, not tens.
- Creating is out of scope. No new list, repo, gist, or file creation in the TUI; `gh` and github.com own creation.
- Mutation tiers decide what a key may do. Reversible list-membership removals (`gh-stars` remove from Star List) and cheap personal deletes (a gist, a star list) require a `y` confirm (deletes state irreversibility in words). Repo-level destructive actions (delete, archive, transfer, visibility) are never offered (`gh-repos` is strictly read-only with no selection); `gh-stars` has no unstar action.
- Metadata and content edits are never in-TUI forms. Delegate to `gh` (`gh-gists` `e` runs `gh gist edit`) or open github.com with `enter`/`o`; repo title, description, and topics stay on github.com.
- The TUI launches only when stdin and stdout are both terminals; otherwise exit 2 with `error: requires an interactive terminal` on stderr. Any arguments exit 2 with `error: unexpected arguments; run without arguments in an interactive terminal` on stderr.

## Terminal lifecycle and Bubble Tea v2

- Use a declarative `View() tea.View` per frame: set `AltScreen = true` and `MouseMode` on every returned view.
- Bubble Tea v2 `Program.Run()` owns terminal cleanup on normal exit, errors, and recovered panics. Never add `defer p.RestoreTerminal()` (`RestoreTerminal` resumes Bubble Tea modes after `ReleaseTerminal`), never call `os.Exit` from `Update` (exit via `tea.Quit`), and never emit raw DECSET sequences outside Bubble Tea.
- Never write logs or diagnostics to stdout or stderr while `Program.Run()` owns the screen; gate debug logging via `tea.LogToFile` (env var).
- Guard the pre-`WindowSizeMsg` initial frame (`width == 0 || height == 0`) with a minimal loading placeholder rather than letting it fall through to the `< 40x20` floor notice.
- `ctrl+z` suspend is unbound (Windows lacks `SIGTSTP`/`SIGCONT`); never require suspend for any flow.
- Treat terminal queries (`tea.RequestBackgroundColor`, Kitty keyboard enhancements) as optional upgrades that may arrive late or never (`tea.WithInput(nil)`, SSH, ConEmu, GNU Screen). Never call `lipgloss.HasDarkBackground()` inside a running Bubble Tea program (it competes for stdin).
- No blocking I/O in `Update` or `View`; every fetch, clipboard write, and process launch runs as a `tea.Cmd`.

## Testing

- Test state transitions and key/mouse dispatch without a terminal using synthetic v2 `tea.KeyPressMsg`, `tea.MouseWheelMsg`, `tea.MouseClickMsg`, `tea.WindowSizeMsg`, and `tea.PasteMsg`; unpack `tea.BatchMsg` (`[]tea.Cmd`) in unit tests.
- Golden widths to cover: `100`, `80`, `60`, `40x20`, and `39x19` (`< 72` must be single-pane; `40x20` must not be the floor notice; `39x19` must be), plus mid-run `tea.WindowSizeMsg` transitions (`100 -> 60 -> 39x19 -> 80`) to prove dynamic reflow.
- Assert stripped content (or pin `tea.WithColorProfile(colorprofile.ASCII)` for golden frames), verify `NO_COLOR` preserves non-color cues, test CJK/combining-mark/emoji truncation, and verify refresh cursor stability by stable item ID.
