---
paths:
  - "README.md"
---

# Root README rules

- Keep ASCII-only characters and one trailing newline so `.githooks/pre-commit` passes.
- Write for end users in first person ("My ... extensions"): what each extension is, how to install it, and what it needs. No build, development, design, or tech-stack sections; contributors read `CLAUDE.md` and `just --list`.
- Sections, in order: `# gh-extensions` with a one-line first-person pitch that also names the license inline, `## Extensions`, `## Requirements` (gh login and interactive terminal only; per-extension env vars such as `NO_COLOR` stay in each extension README). No separate `## License` section.
- `## Extensions` is a table linking each `gh-<name>/README.md` with a one-line description and the `gh extension install maoyeedy/gh-<name>` snippet.
- No badge walls, sponsor links, or promotional copy.
