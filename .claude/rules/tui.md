---
paths:
  - "gh-*/internal/tui/**"
  - "internal/tuikit/**"
---

# TUI rules

- Read `docs/tui-conventions.md` before changing keys, hints, wording, status, modals, layout, or styles, and load the `tui-design` skill before changing layout, interaction, or accessibility rules.
- Wire every new key binding across `keys.go` (`tuikit.NewBinding`), `input.go` (`handleKey`), `helpGroups()` for the `?` overlay, footer hints only if primary, and key-dispatch tests.
- Build modals with a title, subject-naming body, `key action` hint pairs (`esc` last), and `tuikit.RenderModalBox`; invalidate stale data via `svc.(interface{ Invalidate() })` and never call GitHub APIs from `tui`.
- Place shared chrome, glyphs, bindings, width/ANSI helpers, and semantic styles in root `internal/tuikit` and formatting in `internal/humanize`; keep syntax highlighting in `internal/highlight` (16-color SGR with default foreground and per-line `\x1b[0m` reset, never `terminal256`).
