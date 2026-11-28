# Shared TUI conventions

Applies to `gh-gists`, `gh-repos`, and `gh-stars`: the hand-rolled Bubble Tea v2 / Lip Gloss v2 browsers in this monorepo. It owns everything the extensions must render and respond to identically. Each extension's `internal/tui` and keymap are the implementation; this file is the contract.

Read it before changing `internal/tui`, adding a key, a modal, a hint or a user-facing string in either extension.

## Product shape

- Both are TUI-only, full-screen alternate-screen two-pane browsers: a fixed-width list on the left, a detail pane on the right, one pane focused at a time. Each launches directly via bare `gh gists` or `gh stars` -- no subcommands (no `tui` subcommand), no `--help`, and no line-oriented CLI formats (`--list`, `--json`, `--tsv`). Scripted or ad-hoc queries belong to `gh` / `gh api`.
- The TUI exists to scan a large personal collection and act on one item fast: filter, preview, copy, open, delete. Hundreds of stars or gists is the design target, not tens.
- Creating is out of scope. No new list, repo, gist or file creation in the TUI; `gh` and github.com do that better.
- Mutation tiers decide what a key may do. Reversible toggles (unstar, list membership in gh-stars) run behind a confirm and are always allowed. Cheap personal deletes (a gist, a star list) are allowed with a `y` confirm that states irreversibility. Repo-level destructive actions (delete, archive, transfer, visibility) are never offered; gh-repos is strictly read-only with no selection.
- Metadata and content edits are never in-TUI forms. Delegate to `gh` (gh-gists `e` runs `gh gist edit`) or open github.com with `enter`/`o`; repo title, description and topics stay on github.com.
- The TUI launches only when stdin and stdout are both terminals; otherwise both exit 2 with `error: requires an interactive terminal` on stderr. Any arguments exit 2 with `error: unexpected arguments; run without arguments in an interactive terminal` on stderr. stderr is diagnostics and never gates the screen.
- Errors and diagnostics go to stderr; the TUI owns the screen.

## Layout

- Frame is three rows of structure: header (breadcrumb), body, footer. Body height is `height - 2`; never draw outside it.
- Left-top pane header aligns across all extensions: row 1 is the app header (`gh gists`, `gh repos`, `gh stars`), row 2 is the pane title (`focusGlyph` `\u25b8 ` + bold cyan `stylePaneTitleFocused` when focused, two spaces + faint `stylePaneTitleDim` when unfocused), and row 3 is a horizontal rule (`\u2500`, `styleSeparator`) across both panes when search is inactive. Only the pane title sits above the rule; the left pane replaces its rule in-place with `/` search when active, and the right pane places metadata, description, and tabs below its rule so list and detail headers align cleanly.
- Panes sit side by side with a 3-cell faint gutter `" \u2502 "` (U+2502). The renderer keeps one origin constant per pane.
- The left list pane is fixed width; the right pane takes the remainder with a 10-column floor. A >=100-column terminal may widen the list pane by one step.
- Breakpoint ladder: `< 40` columns or `< 20` rows is the floor state; `< 72` collapses to the focused pane only (no gutter); `>= 72` is two panes.
- Every width must have the single-pane fallback. Never let a second pane exist at a width where its content cannot render.
- Measure with `lipgloss.Width`/`stripANSI`, never `len`. Truncate rows with a `...` ellipsis; never wrap inside a row.
- Optional fields drop right-to-left (stars, then language, then badges) before a name clips below its readable floor. A hidden field is honest; a mid-word name is not.
- In collection-plus-preview browsers (`gh-gists`, `gh-repos`), left-pane rows show the item title and flush-right visibility tag (`public`/`private`/`secret`/`internal`, hidden below `minListVisWidth` = 34 cols) only; omit relative ages and file counts from left-pane rows so titles clip less, and show timestamps in the right-pane metadata line instead.
- In file-tree views, keep the full pane width with filenames in primary style (`styleRowName` / `styleRepoDir`) and file sizes dimmed (`Faint(true)`) so filenames remain the visual anchor.
- Keep detail/preview header regions a fixed row count across items (for example, always reserve 1 description row in `gh-repos` with faint `(no description)` when empty) so body lines never jump vertically while scanning the list.
- Preview bodies are one scroll, never tabs. Stack every section in reading order under a section rule (bold name + faint `\u2500` fill): gh-repos shows the root file tree, then the README; a multi-file gist shows each file in order (a single-file gist renders bare). The scroll position `N-M/T` sits flush-right on the metadata line and drops first. No tab strip, no `tab` key, no inline key hint inside a pane.
- No fullscreen mode. The preview pane is wide enough to read; below 72 columns the single-pane fallback already gives it the full width.
- Scroll offset math must use the exact row count the renderer reserves (header, pane title, search bar/rule, tab strip, banner). A guessed height drifts the cursor off-screen.

## Keymap

- Navigation: `up`/`k`, `down`/`j`, `pgup`, `pgdown`, `home`, `end`, `left`/`right` between panes.
- Actions: `/` search, `space` select, `enter` act (open in browser in every extension; in gh-stars' list pane it opens the list), `esc` back, `?` help, `ctrl+r` refresh, `ctrl+y` copy URL, `ctrl+d` delete, `ctrl+q`/`ctrl+c` quit.
- Never bind bare `q`, `g`/`G`, `h`/`l`, `ctrl+b`/`ctrl+f`: `q` is a printable key that text entry must receive, `h`/`l`/`g`/`G` are vim habits that surprise a list user, `ctrl+b` is tmux's prefix and `ctrl+f` is readline's forward-char.
- Quit is only `ctrl+q`/`ctrl+c`. `esc` never quits and never loses data; it unwinds one layer.
- `esc` order: close overlay -> focus back to the pane that owns the selection -> clear search -> clear selection -> back to list -> no-op. A selection built across several searches survives until the last unwind; gh-gists owns it in the list pane, gh-stars in the repo pane.
- `enter` never confirms a destructive action; `y` confirms and `n`/`esc` cancels.
- `?` toggles the help overlay closed too.
- Product keys stay local: `s` sort and `p` details in gh-stars; `f` filter, `e` edit and `o` open in gh-gists; `s` sort, `f` filter and `o` open in gh-repos. `o` is an alias of `enter` where it exists. Do not add a key to one extension just because another has it.
- `e` in gh-gists edits a single-file gist directly and lets `gh gist edit` prompt for the file on a multi-file gist.
- A new binding means: `keys.go` entry, handler, help overlay group, footer hint if it earns one, and a test that it fires and that its neighbours still do not.

## Mouse

- gh-gists and gh-repos set `MouseModeCellMotion` and handle only `tea.MouseWheelMsg` and left `tea.MouseClickMsg`; gh-stars captures nothing. No `--mouse` flag. Mouse accelerates; every action stays keyboard-reachable.
- Wheel scrolls the pane under the pointer without moving focus, by the OS lines-per-notch from shared `internal/wheel` (Windows `WheelScrollLines`, `-1` = one screen; 3 elsewhere). Over the list it scrolls the viewport and drags the cursor only to keep it visible.
- Left click focuses the pane under the pointer; on a list row it also moves the cursor there. Clicking the preview ends search typing. Other buttons and drags are ignored; an open modal swallows mouse input.
- Text selection is `shift`+drag while capture is on.
- Hit-testing reads `calcPaneGeometry` and the list's fixed top rows; keep them in step with the renderer.
- Every scroll step must stay cheap in Update and View: memoize expensive renders such as syntax highlighting.
- Test mouse handling with synthetic messages in update tests; no PTY or click-simulation harness. Feel is verified by hand.

## Wording

- One hint grammar everywhere, footer, pane and modal: `key action`, alternates folded with `/` (`n/esc cancel`), pairs joined by two spaces. No colons, no parentheses.
- Footer is two zones. Left hints drop from the right end as width shrinks; `? help  ctrl+q quit` is pinned flush-right and always survives.
- Footer left hints begin with the shared keys in the same order: `/ search  ctrl+y copy  ctrl+d delete` (gh-repos has no delete, so `/ search  ctrl+y copy`). Extension-local keys follow in each extension's own order (`s sort  p details` in gh-stars, `f filter  e edit` in gh-gists, `s sort  f filter` in gh-repos), and those are the ones that drop first.
- Never hint `enter`, its alias `o`, `ctrl+r`, or `esc back` in the footer. They are discoverable in the help overlay (or standard `esc` unwind intuition); the footer stays dedicated to the active actions (`esc clear` still appears only when clearing an active selection).
- Search mode replaces the footer with `esc clear  enter done  up/down navigate`, dropping `navigate` first.
- Status toast: success is `\u2713 message`, failure is `error: message`. Fix the prefix as the kind signal so it survives NO_COLOR. A success toast expires in 2s; a failure toast in 4s, whether a single action failed or a bulk action partly failed.
- Empty states name what is missing and why: loading, no items, no matches for the query, nothing selected. Distinguish them; one generic blank body is not an empty state.
- Pane titles carry counts and transient state: `Gists (N)`, `Lists (N)`, `Repos (N)`, plus one chip for `sort: name` or `N selected`. Drop the chip before clipping the title. Filter and search indicators (`filter: ...`, `search: ...`) live in the top header so they never hide the pane-title `sort:` chip; when `[N selected]` occupies the pane-title chip, any non-default `sort:` chip stays visible in the top header.
- Right-pane (detail/preview) titles render flush-left in bold (`stylePaneTitle`) when unfocused, and `focusGlyph` (`\u25b8 `) + bold cyan (`stylePaneTitleFocused`) when focused, so the detail heading stands out cleanly and aligns with the metadata line below it.
- In-pane errors read `error: message` on one line with a `ctrl+r retry` hint; put the hint on its own line when narrow.
- Below the floor the only string is `terminal too small (needs 40x20)`.

## Selection

- Selection exists only where a bulk delete does (gh-gists, gh-stars). It is marked on checked rows only: `[x]`, bold, no colour. Colour would collide with the star or visibility meaning.
- The count lives in the pane-title chip, never in the footer.
- `esc` never clears a selection from a pane that does not own it and never leaves the owning pane while one exists; bulk destructive actions read the selection and confirm once.

## Modals

- One modal at a time: a single pointer on the model, no stack. Opening a second replaces nothing; keys route to the open modal first.
- Box: rounded border, one row and two columns of padding, content-capped so a small dialog never pads toward a wide terminal edge, and clamped to the terminal minus a margin.
- Title is bold and names the dialog (`Delete List`, `Confirm Delete`, `Keybindings`); the body names its subject and states irreversibility in words.
- Hint line follows the footer grammar, least-important pair first, `esc` pair last, so a narrow box drops leading pairs and keeps the way out.

## Help overlay

- `?` opens and closes it. Its content is generated from the same binding table the footer reads, so it can never drift from the keymap.
- Two-column layout when it fits, one narrow column with truncated descriptions otherwise. Navigation keys stay active but are omitted from the overlay.

## Style

- ANSI 16-colour tokens only, by role: cyan `6` is interactive focus (cursor row, focused title, search prompt); red `1` is error; green `2` is success and public; yellow `3` is warning and the secondary state marker (star count, secret/private badge). Bold is structural (titles, keys, selection); faint is chrome and metadata.
- Star counts pair numeric values + `\u2605` with tiered 16-colour contrast: low tier = faint (`stylePaneSubtitle`), mid tier = yellow `3` (`styleRepoStars`), high tier = bold yellow `3` (`styleRepoStarsHigh`). Thresholds stay extension-local (`gh-repos`: `0` / `1-9` / `>=10`; `gh-stars`: `<100` / `100-999` / `>=1000`).
- Colour never carries meaning alone. Every state also has a glyph, word or position: `\u2713`, `!`, `[x]`, `error:`, `archived`.
- Focus spends exactly two signals on the cursor row: the marker and the accent. Do not also bold it.
- `NO_COLOR` sets `colorprofile.NoTTY` and skips syntax highlighting. Both extensions honour it; never emit colour unconditionally.
- One spinner implementation, ASCII frames, 10 fps. No per-extension animation library.

## Floor

- Hard floor is 40x20 for both extensions. Check it first, before layout or modal, and render the single notice. Do not stack a second dialog-floor notice: one floor, one message.
- Every renderer must be safe at 40x20: no negative widths, no panics, no index past the visible slice.

## Testing

- Test state transitions and key dispatch without a terminal; assert rendered frames only for what the contract pins (hint lines, floor notice, truncation, colour balance).
- Every pinned string and breakpoint in this file gets a test in the extension that implements it.
- Golden widths to cover: 100, 80, 60, 40, and 39x19. Below 72 must be single-pane; 40 must not be the floor notice; 39x19 must be.
- After a layout change, run `just install gh-<name>` then `just snap gh-<name>` (VHS against the real account, 160x45 and 80x24). Read the `.txt` last frame for alignment (exact columns); open the `.png` only for colour or style. Needs `vhs` and `ttyd` on PATH.
- README screenshots live in `gh-<name>/assets/screenshot.png`, regenerated with `just readme-shots`; check them for private names before committing.
- No blocking I/O in the update or render path; every fetch, clipboard write and process launch is a command.
