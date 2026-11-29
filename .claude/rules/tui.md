---
paths:
  - "gh-*/internal/tui/**"
  - "internal/tuikit/**"
---

# TUI rules

- Read `docs/tui/README.md` for product shape, Bubble Tea v2 lifecycle, and testing contracts before modifying `internal/tui` or `internal/tuikit`.
- Set `AltScreen` and `MouseMode` declaratively on `tea.View`; never add `defer p.RestoreTerminal()`, never call `os.Exit` from `Update`, and never print to stdout/stderr while `Program.Run()` owns the screen.
- Never block `Update` or `View` on I/O, never call GitHub APIs from `tui`, and invalidate stale data via `svc.(interface{ Invalidate() })`.
- Place shared chrome, glyphs, bindings, width/ANSI helpers, and semantic styles in root `internal/tuikit`, formatting in `internal/humanize`, and 16-color syntax highlighting in `internal/highlight`.
