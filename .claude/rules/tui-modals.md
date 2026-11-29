---
paths:
  - "gh-*/internal/tui/modal*.go"
  - "internal/tuikit/help.go"
---

# TUI modal rules

- Read `docs/tui/modals.md` before adding or editing modals or the `?` help overlay.
- Keep a single modal pointer on the model, clear cells behind the modal so underlying ANSI cannot bleed through, and build boxes with `tuikit.RenderModalBox`.
- Include a bold dialog title, a subject-naming body (stating irreversibility in words for deletes), `key action` hint pairs (`esc` last), and `y`/`n`/`esc` confirmation (`enter` never confirms deletes).
