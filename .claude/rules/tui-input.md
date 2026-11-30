---
paths:
  - "gh-*/internal/tui/keys*.go"
  - "gh-*/internal/tui/input*.go"
  - "gh-*/internal/tui/navigate*.go"
  - "gh-*/internal/tui/search*.go"
  - "gh-*/internal/tui/selection*.go"
  - "gh-*/internal/tui/actions*.go"
  - "gh-*/internal/tui/sort*.go"
  - "internal/tuikit/binding.go"
---

# TUI input and interaction rules

- Read `docs/tui/interaction.md` before changing keybindings, navigation, search, filter, sort, selection, or external commands.
- Switch on `tea.KeyPressMsg` (not `tea.KeyMsg`) and wire every new binding across `keys.go` (`tuikit.NewBinding`), `input.go` (`handleKey`), `helpGroups()`, primary footer hints if earned, that extension's README key table (`just tuimap` checks it), and dispatch tests.
- Preserve the `esc` unwind order, keep `/` search free of navigation hijack and `tea.PasteMsg` newline submits, and track refresh cursors by stable item ID.
- Launch interactive external editors via `tea.ExecProcess` with nil stdio handles and reload stale data in the callback.
