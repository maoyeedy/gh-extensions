# TUI Keymap, Navigation, and Interaction

Shared input, search/filter/sort, selection, clipboard, and external-handoff contract for `gh-gists`, `gh-repos`, and `gh-stars`.

## Keymap and dispatch

- Match `tea.KeyPressMsg` (not the `tea.KeyMsg` interface) in `Update` so Kitty keyboard release events (`tea.KeyReleaseMsg`) never fire handlers twice.
- Navigation: `up`/`k`, `down`/`j`, `pgup`, `pgdown`, `home`, `end`, `left`/`right` between panes.
- Actions: `/` search, `space` select, `enter` act (open in browser; in `gh-stars`'s list pane it opens the list), `esc` back, `?` help, `ctrl+r` refresh, `ctrl+y` copy URL, `ctrl+d` delete, `ctrl+q`/`ctrl+c` quit.
- Extension-local keys stay local (never mirror a key just because another extension has it): `gh-stars` (`s` sort, `p` details), `gh-gists` (`f` filter, `e` edit, `o` open), `gh-repos` (`s` sort, `f` filter, `p` details, `o` open). `o` aliases `enter` where it exists.
- Reserved and colliding keys -- never bind: bare `q` (printable text entry), `g`/`G`, `h`/`l` (vim habits that surprise list users), `ctrl+b` (tmux prefix), `ctrl+f` (readline forward-char), `ctrl+a` (GNU screen prefix / readline start), `ctrl+\` (SIGQUIT), or `ctrl+i`/`ctrl+h`/`ctrl+m`/`ctrl+[` separately from `Tab`/`Backspace`/`Enter`/`Esc`. Treat Kitty-only chords (`shift+enter`, `ctrl+enter`, `ctrl+tab`) as optional accelerators gated on `KeyboardEnhancementsMsg.SupportsKeyDisambiguation()`.
- Quit is only `ctrl+q`/`ctrl+c`. `esc` never quits and never loses data; it unwinds one layer.
- `enter` never confirms a destructive action; `y` confirms and `n`/`esc` cancels. `?` toggles the help overlay closed too.
- New-binding checklist: `keys.go` (`tuikit.NewBinding`), `input.go` (`handleKey`), `helpGroups()` for the `?` overlay, footer hint only if primary, one row in that extension's README key table (`just tuimap` fails without it), and key-dispatch tests verifying it fires and its neighbors still do not.

## Esc unwind order

- Order: close modal -> focus back to the pane that owns the selection -> cancel/clear search -> clear active filter (`gh-gists`/`gh-repos`) -> clear selection -> back to list -> no-op.
- Never clear or retarget a selection from a pane that does not own it. Focus may leave the owning pane while a selection exists (`gh-stars` `left`), but the other pane must not change what the selection applies to, and the first `esc` there returns focus to the owner. A selection built across searches survives until the last unwind (`gh-gists` owns selection in the list pane; `gh-stars` owns it in the repo pane).

## Search, filter, sort, and cursor stability

- `/` search must stay responsive (`< 100ms`), never intercept printable letters (including `j`/`k`) as navigation while typing, and sanitize `tea.PasteMsg` newlines in single-line search (take the first line or strip `\r`/`\n`; never treat a pasted newline as `Enter`).
- Extension-local filter and sort cycles:
  - `gh-gists`: `f` cycles `all` -> `public` -> `secret` (index 1 must stay `public` for `scripts/readme-shots.sh`). Search is case-insensitive substring across ID, description, filenames, and languages.
  - `gh-repos`: `f` cycles `all` -> `public` -> `private` -> `fork` -> `archived` (index 1 must stay `public`); search supports `is:*` and `lang:`/`language:` tokens plus substring terms; `s` cycles `pushed` (default, no chip) -> `updated` -> `stars` -> `name` -> `language`.
  - `gh-stars`: tokenized fuzzy search in both panes; `s` cycles `GitHub` (default, no chip) -> `name` -> `repos` -> `added` (lists) and `GitHub` -> `name` -> `stars` -> `pushed` -> `language` -> `starred` (repos). Virtual `Unlisted` list is read-only.
- Live-data cursor stability: track the focused item by stable ID (gist ID, repo ID/full name, list ID) across refresh, filter, and sort; if it disappears, select the nearest surviving neighbor rather than resetting to row 0.

## Selection

- Exists only where bulk delete/remove does (`gh-gists`, `gh-stars`).
- Marked on checked rows only: `[x]`, bold, no color (color collides with star/visibility meaning).
- Count lives in the pane-title chip, never in the footer. Bulk destructive actions read the selection and confirm once.
- `gh-stars`: a selection belongs to the Star List it was made in. While it exists, list-pane navigation keeps the focused list (the cursor does not move), so a bulk remove can never target another list. A bulk-remove confirm states how many selected repos the current search hides.
- `gh-stars`: the open list always follows the highlighted row, including while searching the list pane; clearing that search keeps the open list. Only a selection pins it.

## Clipboard and external process handoff

- `ctrl+y` copies URLs via `internal/clipboard` (`clip` on Windows, `pbcopy` on macOS, `wl-copy`/`xclip`/`xsel` elsewhere). Note OS clipboard commands fail over SSH (`tea.SetClipboard` / OSC 52 is a write-only fallback if SSH support is added).
- Interactive external commands (`gh-gists` `e` -> `gh gist edit`) must use `tea.ExecProcess(exec.Command(...), callback)` with `Stdin`/`Stdout`/`Stderr` left nil (so GUI editors like `zed --wait` do not hang `cmd.Wait()`).
- The `tea.ExecProcess` callback must check both child and terminal-restoration errors, invalidate caches, reload externally mutable data (repainting alone shows stale data), and force a full redraw. Single-file gists pass `--filename=<file>`; multi-file gists omit `--filename` so `gh` prompts.
