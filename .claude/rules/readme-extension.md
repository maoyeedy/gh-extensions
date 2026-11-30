---
paths:
  - "gh-*/README.md"
---

# Extension README rules

Audience: someone deciding whether to install the extension and learning to use it. Every line must help them do that.

- Keep ASCII-only characters and one trailing newline so `.githooks/pre-commit` passes.
- Sections, in order: `# gh-<name>`, `## Install`, `## Usage`, `## Keybindings`, `## Notes`.
- Title block: one sentence saying it is a full-screen terminal UI and what it does, then the `assets/screenshot.png` image (absolute `raw.githubusercontent.com/maoyeedy/gh-extensions/master/...` URL).
- `## Install`: the `gh extension install maoyeedy/gh-<name>` block plus one line naming `gh extension upgrade <name>` and `gh extension remove <name>`.
- `## Usage`: the `gh <name>` block, that it needs an interactive terminal and takes no arguments, and any env var it honours (`NO_COLOR`).
- `## Keybindings`: one row per `internal/tui/keys.go` binding, ordered as navigation, panes/views, search/selection, actions, and global keys; `just tuimap` fails when a binding hint has no row or a row names a key no binding handles.
- `## Notes`: a `**Requirements:**` bullet first, then only things a user would otherwise trip over: API limits and their workaround, external programs launched, actions that cannot be undone.

Do not write:

- Scope, "personal tool", "shared as-is", license, or source/issues links (the GitHub sidebar shows them).
- What the extension does not do (no "read-only" or "no delete" notes); the feature list already says what it does.
- Descriptions of what the screenshot already shows, API endpoints, implementation details, tech stack, or build and development steps.
- Badges, sponsor links, or promotional copy.
