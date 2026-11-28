---
paths:
  - "gh-*/README.md"
---

# Extension README rules

- Keep ASCII-only characters and one trailing newline so `.githooks/pre-commit` passes.
- Write for end users, first person where scope comes up ("My daily-driver tool"); no build, development, or tech-stack content, because the release repos do not host source.
- Sections, in order: `# gh-<name>` with a one-line pitch and the `assets/screenshot.png` image (absolute `raw.githubusercontent.com/maoyeedy/gh-extensions/master/...` URL), `## Install`, `## Usage`, `## Keybindings`, `## Notes`. No `## License` section; the scope bullet names MIT inline.
- `## Install` is the `gh extension install maoyeedy/gh-<name>` block plus one line naming `gh extension upgrade <name>` and `gh extension remove <name>`.
- Match every `## Keybindings` row against the extension's `internal/tui/keys.go` and `docs/tui-conventions.md`, ordered as navigation, panes/views, search/selection, actions, and global keys.
- `## Notes` opens with a `**Requirements:**` bullet, then extension-specific caveats, then a source/issues link to `https://github.com/maoyeedy/gh-extensions`. No badge walls or promotional copy.
