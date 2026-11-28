# TUI Guide

Applies when working in `internal/tui`.

## Code Review Checklist

- [ ] New TUI key binding? `keys.go` -> `input.go` -> `?` help overlay -> test
- [ ] New modal? Title + subject-naming body -> hint pairs -> `esc` cancels
- [ ] Cache invalidation? Invalidates via `svc.(interface{ Invalidate() })`; never calls REST directly
- [ ] Shared formatting/API logic placed in `githubapi`/`humanize`/`app` instead of duplicating inside `tui`?

## Pitfalls & Conventions

- `internal/tui` owns its Lip Gloss v2 rendering. Use `RepoRow`, `RootEntry`, and `RepoDetail` from `internal/domain`.
- Preview is one scroll: root file tree, then (when present) a `README.md \u2500\u2500\u2500` section rule (`renderSectionRule`) and the highlighted README. No tabs, no fullscreen; `enter`/`o` open the repo in the browser.
- Read-only: no delete, no archive, no selection. Irreversible repo actions belong on github.com.
- Star count contrast tiers: `0` uses `stylePaneSubtitle` (faint), `1-9` uses `styleRepoStars` (yellow `3`), and `>=10` uses `styleRepoStarsHigh` (bold yellow `3`).
- Truncated (`> 1 MB`) READMEs show an inline banner under the README section rule noting the README is truncated and `o` opens the repo in the browser.
- Syntax highlighting (`highlight.go`): use the direct 16-color ANSI token formatter (`formatANSITokens` / `ansiSGRForToken`) with uncolored default foreground and per-line `\x1b[0m` resets; never use Chroma's `terminal256` + dark themes.
- Pane separator & list alignment: two-pane splits use a 3-cell `" \u2502 "` gutter (`detailStartX`); list rows show title + flush-right `public`/`private`/`internal` only (hiding visibility below `minListVisWidth` = 34 cols; pushed age lives in the right-pane metadata line). Right-pane titles render flush-left in bold when unfocused (`stylePaneTitle`), and `focusGlyph` + bold cyan when focused.
- Right-pane header layout: row 1 title, row 2 horizontal rule (`paneRuleGlyph`, aligned with the left pane's rule), row 3 metadata with flush-right scroll position, row 4 fixed description line (`(no description)` when empty so the body never jumps), body from row 5.
- Header vs pane-title chips: `filter:` and `search:` live in the top header so they never hide the `Repos (N)` `sort: <key>` chip.
- `previewBodyHeight()` must reserve the exact row count `renderPreviewPane()` renders (title, horizontal rule, metadata line, fixed description line); the truncation banner is a body line.
