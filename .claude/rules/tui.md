---
paths:
  - "gh-*/internal/tui/**"
  - "internal/tuikit/**"
  - "internal/wheel/**"
  - "internal/highlight/**"
---

# TUI rules

The contract lives in `docs/tui/`. Read the topic doc for the area you are
touching, then the code it governs. Do not restate a rule in this file: a
second hand copy is exactly what drifts, and nothing checks it.

| Touching | Read |
|---|---|
| modes, focus, search, modal stacking, input precedence | `docs/tui/hierarchy.md` |
| keybindings, `esc` unwind, search/filter/sort, selection, clipboard, `tea.ExecProcess` | `docs/tui/interaction.md` |
| frame, pane geometry, truncation, footer, toasts, colour, spinner | `docs/tui/layout.md` |
| modals, `?` overlay, confirmations | `docs/tui/modals.md` |
| mouse capture, wheel, click hit-testing | `docs/tui/mouse.md` |
| product shape, Bubble Tea v2 lifecycle, testing | `docs/tui/README.md` |
| package layering, service decorator chain, concurrency | `docs/architecture.md` |

`just tuimap` checks the mode map and each extension's README key table;
`just gate` runs it with the rest of the gate.
