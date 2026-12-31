---
paths:
  - "README.md"
  - "gh-*/README.md"
---

# README rules

Two READMEs, two readers: the root one sells the set, each extension one
answers "should I install this and how do I use it". Every line has to serve
that reader.

Both: ASCII only with one trailing newline,
and none of badges, sponsor links, promotional copy, scope notes, "shared
as-is", licence, source/issues links, or design, development, build, tech-stack
and upgrade/list command sections.

## Root README

Audience: someone landing on the monorepo to learn what these are and how to install them.

- Sections, in order: `# gh-extensions` (with `icon.svg` inline before the name), `## Extensions`, `## Requirements`.
- Title block: one first-person sentence ("My `gh` TUI extensions for viewing ...") framing them as viewers with a quick delete, then the header screenshot. "TUI" already says "from the terminal".
- `## Extensions`: a table of Extension (linking `gh-<name>/README.md`), What it does (one line, verbs only), and Install (`gh extension install maoyeedy/gh-<name>`); nothing below the table.
- `## Requirements`: `gh` login, and that these are full-screen TUIs for an interactive terminal only.
- No per-extension details (env vars such as `NO_COLOR`, keys, caveats; they live in each extension README) and no per-extension screenshot table or row: the extensions share one layout, so at table size they look identical (tried and rejected).

## Extension README

Audience: someone deciding whether to install this one and learning to use it.

- Sections, in order: `# gh-<name>`, `## Install`, `## Usage`, `## Keybindings`, `## Notes`.
- Title block: one sentence saying it is a full-screen terminal UI and what it does, then `assets/screenshot.png` and `assets/screenshot-dark.png` (absolute `raw.githubusercontent.com/maoyeedy/gh-extensions/master/...` URL).
- `## Install`: the `gh extension install maoyeedy/gh-<name>` block plus one line naming `gh extension upgrade <name>` and `gh extension remove <name>`.
- `## Usage`: the `gh <name>` block, that it needs an interactive terminal and takes no arguments, and any env var it honours (`NO_COLOR`).
- `## Keybindings`: one row per `internal/tui/keys.go` binding, ordered navigation, panes/views, search/selection, actions, and global keys; `just tuimap` fails when a binding hint has no row or a row names a key no binding handles.
- `## Notes`: a `**Requirements:**` bullet first, then only things a user would otherwise trip over: API limits and their workaround, external programs launched, actions that cannot be undone.
- Do not describe what the screenshot already shows, do not say what the extension does not do, and do not document API endpoints or implementation details; the feature list already says what it does.
