# TUI Guide

Applies when working in `internal/tui`.

## Code Review Checklist

- [ ] New TUI key binding? `keys.go` -> `model.handleKey` -> `?` help overlay -> test
- [ ] New modal? Title + subject-naming body -> hint pairs -> `esc` cancels
- [ ] Cache invalidation? Invalidates via `svc.(interface{ Invalidate() })`; never calls REST directly
- [ ] Shared formatting/API logic placed in `githubapi`/`humanize`/`app` instead of duplicating inside `tui`?

## Pitfalls & Conventions

- `internal/tui` owns its Lip Gloss v2 rendering. Use `GistRow`/`GistFile` from `internal/domain`.
- Multi-file tab strip renders at the top of the right pane only when `len(files) > 1` (with `renderHint("tab", "switch")` when space allows); `tab`/`shift+tab` cycles file tabs from either pane.
- Right-pane header renders a horizontal rule (`paneRuleGlyph`) directly below the title, aligned with the left pane's rule.
- Visibility filter (`f`) cycles `all` / `public` / `secret` and displays `filter: <mode>` in the top header.
- Truncated (`> 1 MB`) files show a clear inline banner noting the file is truncated and `o` opens the full gist in the browser.
- Syntax highlighting (`highlight.go`): use the direct 16-color ANSI token formatter (`formatANSITokens` / `ansiSGRForToken`) with uncolored default foreground and per-line `\x1b[0m` resets; never use Chroma's `terminal256` + dark themes like `monokai`.
- Pane separator & list alignment: two-pane splits use a 3-cell `" \u2502 "` gutter (`detailStartX`); list rows show title + flush-right `public`/`secret` only (hiding visibility below `minListVisWidth` = 34 cols; updated age lives in the right-pane metadata line). Right-pane titles render flush-left in bold when unfocused (`stylePaneTitle`), and `focusGlyph` + bold cyan when focused.
- External edit (`e`) must pass `--filename=<file>` to `gh gist edit` (a positional `<file>` uploads a local file instead of opening an editor), and must leave `cmd.Stdin`/`Stdout`/`Stderr` nil so `tea.ExecProcess` wires real console handles (attaching a pipe/buffer to capture stderr can hang `cmd.Wait()` with GUI editors like `zed --wait` that spawn detached processes inheriting stdio).
