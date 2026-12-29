# TUI Modals and Help Overlay

Shared dialog, overlay compositing, confirmation, and help-overlay contract for `gh-gists`, `gh-repos`, and `gh-stars`.

## Single-modal architecture

- One modal at a time: a single pointer on the model, no stack.
- Keys route to the open modal first (except `ctrl+q`/`ctrl+c` quit). An open modal swallows mouse input.

## Sizing, compositing, and modality

- Build modal boxes via `tuikit.RenderModalBox`: square single-line border tinted with `tuikit.AccentColor`, 1 row and 2 columns of padding, content-capped (never padded toward a wide terminal edge), and clamped to the terminal minus a margin (cap prose modals around 60-80% of terminal width, max ~80 columns).
- Clear all cells behind the modal (opaque background) so underlying pane text or ANSI escapes cannot bleed through.
- Do not rely on `Faint` background dimming alone for modality (terminals may ignore `faint`); border, title, and hint line must carry modality under `NO_COLOR`.

## Content, confirmations, and hints

- Title is bold and names the dialog (`Delete List`, `Confirm Delete`, `Keybindings`, `Repo Details`, `List Details`).
- Body names its subject and states irreversibility in words for every destructive delete. Truncating a long subject must never cut off that warning.
- Hint line follows the footer `key action` grammar, least-important pair first and `esc` pair last, so a narrow box drops leading pairs and keeps the exit path.
- Destructive confirmations require `y` to confirm and `n`/`esc` to cancel (never `enter`).
- Async modal submissions (such as bulk removals in `gh-stars`) lock input (`submitting...`) and display inline errors or a partial-failure retry modal.

## Help overlay

- `?` opens and closes the help overlay.
- Generated via `internal/tuikit/help.go` from the same `helpGroups()` binding table the footer reads so it cannot drift from `keys.go`.
- Two-column layout when it fits, one narrow column with truncated descriptions otherwise; scrollable (`j`/`k`, `pgup`/`pgdown`) when tall. Navigation keys stay active and are omitted from the overlay.
