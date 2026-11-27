# Shared TUI conventions

Applies to `gh-gists` and `gh-star-lists`: the two hand-rolled Bubble Tea v2 / Lip Gloss v2 browsers in this workspace. It owns everything the two must render and respond to identically. Each repo's `internal/tui`, `docs/agents/tui.md` and keymap are the implementation; this file is the contract.

Read it before changing `internal/tui`, adding a key, a modal, a hint or a user-facing string in either repo.

This file lives in the private `gh-extensions` workspace only. A published clone's own `docs/agents/tui.md` and `internal/tui` stand alone; the `../TUI-CONVENTIONS.md` pointer is a workspace convenience, never a build input.

## Product shape

- Both are TUI-only, full-screen alternate-screen two-pane browsers: a fixed-width list on the left, a detail pane on the right, one pane focused at a time. Each launches directly via bare `gh gists` or `gh star-lists` -- no subcommands (no `tui` subcommand), no `--help`, and no line-oriented CLI formats (`--list`, `--json`, `--tsv`). Scripted or ad-hoc queries belong to `gh` / `gh api`.
- The TUI exists to scan a large personal collection and act on one item fast: filter, preview, copy, open, delete. Hundreds of stars or gists is the design target, not tens.
- Creating is out of scope. No new list, repo, gist or file creation in the TUI; `gh` and github.com do that better. The TUI only reads and deletes.
- The TUI launches only when stdin and stdout are both terminals; otherwise both exit 2 with `error: requires an interactive terminal` on stderr. Any arguments exit 2 with `error: unexpected arguments; run without arguments in an interactive terminal` on stderr. stderr is diagnostics and never gates the screen.
- Errors and diagnostics go to stderr; the TUI owns the screen.

## Layout

- Frame is three rows of structure: header (breadcrumb), body, footer. Body height is `height - 2`; never draw outside it.
- Panes sit side by side with a 3-cell faint gutter `" \u2502 "` (U+2502). The renderer keeps one origin constant per pane.
- The left list pane is fixed width; the right pane takes the remainder with a 10-column floor. A >=100-column terminal may widen the list pane by one step.
- Breakpoint ladder: `< 40` columns or `< 20` rows is the floor state; `< 72` collapses to the focused pane only (no gutter); `>= 72` is two panes.
- Every width must have the single-pane fallback. Never let a second pane exist at a width where its content cannot render.
- Measure with `lipgloss.Width`/`stripANSI`, never `len`. Truncate rows with a `...` ellipsis; never wrap inside a row.
- Optional fields drop right-to-left (stars, then language, then badges) before a name clips below its readable floor. A hidden field is honest; a mid-word name is not.
- Scroll offset math must use the exact row count the renderer reserves (header, pane title, search bar, tab strip, banner). A guessed height drifts the cursor off-screen.

## Keymap

- Navigation: `up`/`k`, `down`/`j`, `pgup`, `pgdown`, `home`, `end`, `left`/`right` between panes.
- Actions: `/` search, `space` select, `enter` act, `esc` back, `?` help, `ctrl+r` refresh, `ctrl+y` copy URL, `ctrl+d` delete, `ctrl+q`/`ctrl+c` quit.
- Never bind bare `q`, `g`/`G`, `h`/`l`, `ctrl+b`/`ctrl+f`: `q` is a printable key that text entry must receive, `h`/`l`/`g`/`G` are vim habits that surprise a list user, `ctrl+b` is tmux's prefix and `ctrl+f` is readline's forward-char.
- No mouse. Neither repo enables `MouseMode`, handles `tea.Mouse*Msg` or ships a `--mouse` flag. Capturing the pointer steals the terminal's text selection, and nothing in the keymap needs it.
- Quit is only `ctrl+q`/`ctrl+c`. `esc` never quits and never loses data; it unwinds one layer.
- `esc` order: fullscreen -> close overlay -> focus back to the pane that owns the selection -> clear search -> clear selection -> back to list -> no-op. A selection built across several searches survives until the last unwind; gh-gists owns it in the list pane, gh-star-lists in the repo pane.
- `enter` never confirms a destructive action; `y` confirms and `n`/`esc` cancels.
- `?` toggles the help overlay closed too.
- Product keys stay local: `s` sort and `p` details in gh-star-lists, `tab`/`shift+tab` files, `e` edit and `o` open in gh-gists. Do not add a key to one repo just because the other has it.
- A new binding means: `keys.go` entry, handler, help overlay group, footer hint if it earns one, and a test that it fires and that its neighbours still do not.

## Wording

- One hint grammar everywhere, footer, pane and modal: `key action`, alternates folded with `/` (`n/esc cancel`), pairs joined by two spaces. No colons, no parentheses.
- Footer is two zones. Left hints drop from the right end as width shrinks; `? help  ctrl+q quit` is pinned flush-right and always survives.
- Footer left hints begin with the same three in the same order: `/ search  ctrl+y copy  ctrl+d delete`. Repo-local keys follow in the repo's own order (`s sort  p details` in gh-star-lists, `e edit  o open` in gh-gists), and those are the ones that drop first.
- Never hint `enter` or `ctrl+r` in the footer. They are discoverable in the help overlay; the footer is for the five actions that matter now.
- Search mode replaces the footer with `esc clear  enter done  up/down navigate`, dropping `navigate` first.
- Status toast: success is `\u2713 message`, failure is `error: message`. Fix the prefix as the kind signal so it survives NO_COLOR. A success toast expires in 2s; a failure toast in 4s, whether a single action failed or a bulk action partly failed.
- Empty states name what is missing and why: loading, no items, no matches for the query, nothing selected. Distinguish them; one generic blank body is not an empty state.
- Pane titles carry counts and transient state: `Gists (N)`, `Lists (N)`, `Repos (N)`, plus one chip for `sort: name` or `N selected`. Drop the chip before clipping the title.
- In-pane errors read `error: message` on one line with a `ctrl+r retry` hint; put the hint on its own line when narrow.
- Below the floor the only string is `terminal too small (needs 40x20)`.

## Selection

- Selection is marked on checked rows only: `[x]`, bold, no colour. Colour would collide with the star or visibility meaning.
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
- Colour never carries meaning alone. Every state also has a glyph, word or position: `\u2713`, `!`, `[x]`, `error:`, `archived`.
- Focus spends exactly two signals on the cursor row: the marker and the accent. Do not also bold it.
- `NO_COLOR` sets `colorprofile.NoTTY` and skips syntax highlighting. Both repos honour it; never emit colour unconditionally.
- One spinner implementation, ASCII frames, 10 fps. No per-repo animation library.

## Floor

- Hard floor is 40x20 for both repos. Check it first, before layout or modal, and render the single notice. Do not stack a second dialog-floor notice: one floor, one message.
- Every renderer must be safe at 40x20: no negative widths, no panics, no index past the visible slice.

## Testing

- Test state transitions and key dispatch without a terminal; assert rendered frames only for what the contract pins (hint lines, floor notice, truncation, colour balance).
- Every pinned string and breakpoint in this file gets a test in the repo that implements it.
- Golden widths to cover: 100, 80, 60, 40, and 39x19. Below 72 must be single-pane; 40 must not be the floor notice; 39x19 must be.
- No blocking I/O in the update or render path; every fetch, clipboard write and process launch is a command.
