# TUI Layout, Wording, and Style

Shared visual contract for `gh-gists`, `gh-repos`, and `gh-stars` (`internal/tuikit`, `internal/highlight`, and each extension's `internal/tui`).

## Frame and pane geometry

- Frame is three rows of structure: top header, body (`height - 2`), footer. Never draw outside the body height.
- Top header: `gh-gists` and `gh-repos` render a persistent search row: idle shows the app name + dim `/ search...` placeholder + `filter:` / committed `search:` chips; active `/` search shows `/ query_` (tail-truncated) in the header row. `gh-stars` renders a breadcrumb (`gh stars > <list>`).
- Row 2 pane titles: focused pane uses `tuikit.FocusGlyph` (`\u25b8 `) + bold blue accent `tuikit.StylePaneTitleFocused`. Unfocused left-pane titles (and `gh-stars`'s right-pane list title) use two spaces + `tuikit.StylePaneTitleDim`; unfocused preview titles in `gh-gists`/`gh-repos` render flush-left bold `tuikit.StylePaneTitle`.
- Row 3 horizontal rule (`\u2500`, `tuikit.StyleSeparator`, accent blue) runs across both panes whenever search is inactive (omitted on empty/loading preview in `gh-gists`/`gh-repos`); the persistent header search means the rule is no longer replaced in `gh-gists`/`gh-repos`. In `gh-stars` active `/` search still replaces that pane's rule in-place.
- Panes sit side by side with a 3-cell faint gutter `" \u2502 "` (U+2502). Left pane width is fixed (`gh-gists` and `gh-repos`: `28` cols, widening to `34` at `>= 100`; `gh-stars`: fixed `24` cols); right pane takes the remainder with a `10`-column floor.
- Breakpoint ladder and floor: `< 40` columns or `< 20` rows is the hard floor (checked first, before layout or modal, rendering only `terminal too small (needs 40x20)`; never stack a second dialog floor); `< 72` collapses to the focused pane only (no gutter); `>= 72` is two panes. Every renderer must be safe at `40x20` (no negative widths, no panics, no index past the visible slice).
- No fullscreen mode. The single-pane fallback below 72 columns already gives the active pane the full width.
- Keep scroll-offset math tied to the exact row count the renderer reserves (header, pane title, search bar/rule, banner). `pgup`/`pgdown` retain 1 row of overlap where applicable.

## Width measurement, truncation, and virtualization

- Measure with `lipgloss.Width` / `tuikit.StripANSI`, never `len`. Lip Gloss v2 `Style.Width`/`Height` includes borders and padding; subtract `GetHorizontalBorderSize()` / `GetHorizontalPadding()` when computing inner content width.
- Never byte-slice or rune-slice styled strings (severs `\x1b[0m` and bleeds styles across panes); truncate raw text before styling or use `lipgloss.NewStyle().Inline(true).MaxWidth(w)`.
- Truncate with ASCII `...` and never wrap inside a row: tail-truncate names and titles (`name...`); start- or middle-truncate file paths (`.../dir/file.go`) so the filename survives; start-truncate live search queries (`...tail_`) so the typed end and cursor stay visible, while committed-query header chips stay tail-truncated (they are read, not typed). Truncate raw text with `tuikit.TruncateToWidth` / `tuikit.TruncateToWidthTail`, which cut on grapheme cluster boundaries.
- Slice lists to the visible viewport (`offset..offset+paneH`) before styling or measuring rows; avoid uncached width/string rebuilds in `View()`.
- Ban variation-selector emoji from aligned columns; note box-drawing (`\u2500`, `\u2502`) and `\u2605` are East Asian Ambiguous width in CJK locales. Test CJK, combining marks, and emoji in row truncation.

## Rows, preview, and clutter audit

- Clutter audit budget: border-nesting depth `<= 1` (no outer app frame; modals sit at depth 1); at most 1 color cue + 1 non-color cue per state; never place a marker on 100% of rows; never place a variable-width field to the right of a fixed-width flush-right badge.
- Collection-plus-preview browsers (`gh-gists`, `gh-repos`): left-pane rows show the item title and flush-right visibility tag (`public`/`private`/`secret`/`internal`, hidden below `minListVisWidth = 34` or when `nameBudget < 8`) only; timestamps and `fork`/`archived` badges belong in the right-pane metadata line. `public` is the default state and renders faint; only `secret`/`private`/`internal` take the yellow warning slot.
- `gh-stars` repo rows render `cursor + [x] + stars + name + badges + language`, dropping optional fields before clipping `name` below `repoMinNameWithUX = 30`.
- File-tree views keep the full pane width with filenames in primary style (`styleRowName` / `styleRepoDir`) and file sizes dimmed (`Faint(true)`).
- Keep preview header regions a fixed row count across items (for example, `gh-repos` reserves 1 description row with faint `(no description)` when empty) so body lines never jump vertically while scanning.
- Preview bodies are one scroll, never tabs: stack sections in reading order under `tuikit.RenderSectionRule` (bold name + faint `\u2500` fill); a single-file gist renders bare; `> 1 MB` files show an inline yellow truncation banner (`! Truncated (> 1 MB); press o to open in browser`). `gh-repos` previews only the root file tree (which already lists README.md); README content is never inlined, so the tree is not duplicated below. The scroll position `N-M/T` sits flush-right on the metadata line and drops first.

## Wording, footer, toasts, and states

- One hint grammar everywhere (footer, pane, and modal): `key action`, alternates folded with `/` (`n/esc cancel`), pairs joined by two spaces. No colons, no parentheses.
- Footer is two zones: `? help  ctrl+q quit` is pinned flush-right and always survives; left hints drop from the right end, starting with shared keys (`/ search  ctrl+y copy  ctrl+d delete`, omitting `ctrl+d` in `gh-repos`), followed by extension-local keys (`s sort  p details` in `gh-stars`; `f filter  e edit` in `gh-gists`; `s sort  f filter  p details` in `gh-repos`). Never hint `enter`, `o`, `ctrl+r`, or `esc back` (`esc clear` appears only when clearing an active selection).
- Search mode replaces the footer with `esc clear  enter done  up/down navigate`, dropping `navigate` first.
- Pane titles carry counts and at most one chip (`sort: <name>` or `N selected`, dropped before clipping): `Gists (N)`, `Lists (N)`, `Repos (N)`; when a filter/search hides rows, collection browsers show `Gists (shown/total)` / `Repos (shown/total)`. Filter and committed search indicators live in the top header in `gh-gists`/`gh-repos` so they never hide `sort:`.
- Status toasts: success is `\u2713 message` (2s), failure is `error: message` (4s). Keep the prefix as the non-color kind signal; do not style refusals or errors with the `\u2713` success prefix. A toast sits in the left zone and never hides the pinned right-zone hints (`? help  ctrl+q quit`); only at very narrow widths (under ~12 cells left) does the full-width toast take over.
- Empty states name what is missing and why (loading, no items, no matches for the query, nothing selected). During `ctrl+r` refresh, keep last-known-good rows visible rather than blanking the screen, and surface partial failures without hiding loaded rows.
- In-pane errors read `error: message` on one line with a `ctrl+r retry` hint (own line when narrow).

## Style, color, highlight, and spinner

- ANSI 16-color tokens only (`internal/tuikit/styles.go`): blue `12` (`tuikit.AccentColor`) is interactive focus and borders (cursor row, focused title, search prompt, pane rules/separators, modal border -- matching the sibling `res` picker); red `1` is error; green `2` is success; yellow `3` is warning and the secondary state marker (star count, secret/private badge); `public` is faint. Bold is structural (titles, keys, selection); faint is chrome and metadata. Modal boxes use square single-line borders (`lipgloss.NormalBorder()`) with the accent border color; rounded corners are opt-out default.
- Star contrast tiers (`\u2605`): low = `tuikit.StylePaneSubtitle` (faint), mid = `styleRepoStars` (yellow `3`), high = `styleRepoStarsHigh` (bold yellow `3`). Thresholds stay extension-local (`gh-repos`: `0` / `1-9` / `>=10`; `gh-stars`: `<100` / `100-999` / `>=1000`).
- Color never carries meaning alone; pair every state with a glyph, word, or position (`\u2713`, `!`, `[x]`, `error:`, `archived`). Focus spends exactly two signals on the cursor row (marker and cyan accent -- do not also bold it).
- `NO_COLOR` sets `colorprofile.NoTTY` and skips syntax highlighting. Never emit color unconditionally.
- Syntax highlighting (`internal/highlight`): 16-color SGR with default foreground and `\x1b[0m` before every `\n` (never `terminal256` or fixed bright white `\x1b[97m`), normalizing `\r\n`/`\r` and tabs, memoized (`memoCap = 64`).
- One shared ASCII spinner (`internal/tuikit/spinner.go`, 10 fps). No per-extension animation library.
