---
paths:
  - "README.md"
---

# Root README rules

- Keep ASCII-only characters and one trailing newline so `.githooks/pre-commit` passes.
- Include an `## Extensions` table linking each `gh-<name>/README.md` with its `gh <name>` command, one-line description, and `gh extension install maoyeedy/gh-<name>` snippet.
- State the shared two-pane, read-and-delete, `gh`-delegated auth design and casual personal-tool scope concisely.
- Point `## Development` to `just --list`, `just hooks`, `just check`, `just install <ext>`, and `gh-<name>/vX.Y.Z` release tags; never embed a recipe table or badge wall.
- End with `## License` linking to `LICENSE`.
