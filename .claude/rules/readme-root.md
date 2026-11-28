---
paths:
  - "README.md"
---

# Root README rules

Audience: someone landing on the monorepo who wants to know what the extensions are and how to install them.

- Keep ASCII-only characters and one trailing newline so `.githooks/pre-commit` passes.
- Sections, in order: `# gh-extensions`, `## Extensions`, `## Requirements`.
- Title block: one first-person sentence ("My `gh` TUI extensions for viewing ...") framing them as viewers with a quick delete, then the header screenshot. No license, "shared as-is", or "from the terminal" filler; "TUI" already says it.
- `## Extensions`: a table of Extension (linking `gh-<name>/README.md`), What it does (one line, verbs only), and Install (`gh extension install maoyeedy/gh-<name>`); nothing below the table.
- `## Requirements`: `gh` login, and that these are full-screen TUIs for an interactive terminal only.

Do not write:

- Development, build, design, tech-stack, scope, or license sections; contributors read `CLAUDE.md` and `just --list`.
- A table or row of per-extension screenshots: the extensions share one layout, so at table size they look identical and add nothing (tried and rejected).
- Per-extension details (env vars such as `NO_COLOR`, keys, caveats); they live in each extension README.
- Upgrade/list commands, badges, sponsor links, or promotional copy.
