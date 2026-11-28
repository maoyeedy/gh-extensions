# TUI Guide

Applies when working in `internal/tui`.

## Code Review Checklist

- [ ] New TUI key binding? `keys.go` -> `input.go` -> `?` help overlay -> test
- [ ] New modal? Title + subject-naming body -> hint pairs -> `esc` cancels
- [ ] Cache invalidation? Invalidates via `svc.(interface{ Invalidate() })`; never calls REST directly
- [ ] Shared formatting/API logic placed in `githubapi`/`humanize`/`app` instead of duplicating inside `tui`?

## Pitfalls & Conventions

- `internal/tui` owns its Lip Gloss v2 rendering. Use `RepoRow`, `RootEntry`, and `RepoDetail` from `internal/domain`.
- Preview tabs show `[Files (N)] [README]` (`[Files]` is the default tab; available `[README]` uses `styleTabAvailable` bold emphasis, plus `renderHint("tab", "switch")` when space allows) when a README exists, or `[Files (N)]` alone when no README exists. `tab`/`shift+tab` switches tabs from either pane; `enter` opens fullscreen directly into `[README]` (when present) and `esc` restores the prior tab.
- Star count contrast tiers: `0` uses `stylePaneSubtitle` (faint), `1-9` uses `styleRepoStars` (yellow `3`), and `>=10` uses `styleRepoStarsHigh` (bold yellow `3`).
- Truncated (`> 1 MB`) READMEs show a clear inline banner noting the README is truncated and `o` opens the repo in the browser.
- Syntax highlighting (`highlight.go`): use the direct 16-color ANSI token formatter (`formatANSITokens` / `ansiSGRForToken`) with uncolored default foreground and per-line `\x1b[0m` resets; never use Chroma's `terminal256` + dark themes.
- Pane separator & list alignment: two-pane splits use a 3-cell `" \u2502 "` gutter (`detailStartX`); list rows show title + flush-right `public`/`private`/`internal` only (hiding visibility below `minListVisWidth` = 34 cols; pushed age lives in the right-pane metadata line). Right-pane titles render flush-left in bold when unfocused (`stylePaneTitle`), and `focusGlyph` + bold cyan when focused.
- Right-pane header layout: row 1 title, row 2 horizontal rule (`paneRuleGlyph`, aligned with the left pane's rule), row 3 metadata, row 4 fixed description line (`(no description)` when empty so tabs never jump), row 5 tab strip.
- Header vs pane-title chips: `filter:` and `search:` live in the top header so they never hide the `Repos (N)` `sort: <key>` chip; when `[N selected]` occupies the pane-title slot, non-default `sort:` also renders in the top header.
- `previewBodyHeight()` must reserve the exact row count `renderPreviewPane()` renders (title, horizontal rule, metadata line, fixed description line, tab strip, optional truncation banner).
