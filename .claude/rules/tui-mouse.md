---
paths:
  - "gh-*/internal/tui/mouse*.go"
  - "internal/wheel/**"
---

# TUI mouse rules

- Read `docs/tui/mouse.md` before changing mouse capture, wheel scrolling, or click hit-testing.
- Set `tea.MouseModeCellMotion` on `tea.View` (`gh-gists`, `gh-repos`), scroll the pane under the pointer via `internal/wheel` without moving focus, and swallow mouse input while a modal is open.
- Keep hit-testing aligned with `calcPaneGeometry` and fixed top rows, memoize expensive renders, and test with synthetic `tea.MouseWheelMsg` / `tea.MouseClickMsg`.
