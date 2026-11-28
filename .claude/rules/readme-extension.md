---
paths:
  - "gh-*/README.md"
---

# Extension README rules

- Keep ASCII-only characters and one trailing newline so `.githooks/pre-commit` passes.
- Follow the exact section order: `# gh-<name>` with one-line pitch and the `assets/screenshot.png` image (absolute `raw.githubusercontent.com/maoyeedy/gh-extensions/master/...` URL), `## Install`, `## Usage`, `## Keybindings`, `## Notes`, `## License`.
- Keep `## Install` limited to `gh extension install maoyeedy/gh-<name>` plus one line naming `gh extension upgrade <name>` and `gh extension remove <name>`; omit local clone, build, and `just` instructions because end-user extension repos do not host development source.
- Match every row in the `## Keybindings` table against the extension's `internal/tui/keys.go` and `docs/tui-conventions.md`, ordered as navigation, panes/views, search/selection, actions, and global keys.
- Open `## Notes` with a `**Requirements:**` bullet; include extension-specific caveats and a source/issues link to `https://github.com/maoyeedy/gh-extensions` under `## Notes`, with no badge walls or promotional copy.
