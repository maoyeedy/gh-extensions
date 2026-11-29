---
paths:
  - "gh-*/internal/tui/render*.go"
  - "gh-*/internal/tui/geometry*.go"
  - "gh-*/internal/tui/viewport*.go"
  - "gh-*/internal/tui/styles*.go"
  - "internal/tuikit/layout.go"
  - "internal/tuikit/footer.go"
  - "internal/tuikit/styles.go"
  - "internal/tuikit/text.go"
  - "internal/tuikit/spinner.go"
  - "internal/highlight/**"
---

# TUI layout and style rules

- Read `docs/tui/layout.md` before changing frame geometry, pane layout, truncation, hints, toasts, or colors.
- Measure widths with `lipgloss.Width` / `tuikit.StripANSI` (never `len`), never slice already-styled ANSI strings, and slice lists to the visible viewport before styling rows.
- Enforce the `40x20` hard floor (guard `0x0` pre-`WindowSizeMsg` with a loading placeholder), `< 72` single-pane fallback, `NO_COLOR`, and 16-color tokens with non-color cues.
- Keep `internal/highlight` on 16-color SGR with default foreground and `\x1b[0m` before every `\n` (never `terminal256` or `\x1b[97m`).
