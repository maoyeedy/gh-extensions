# gh-extensions monorepo

Monorepo for personal daily-driver `gh` CLI extensions (`gh-gists`, `gh-repos`, `gh-stars`) sharing one Go module, CI, hooks, and TUI grammar.

## Product

- Treat every extension as a viewer first: a fast two-pane scanner (list on left, detail on right) for your own gists, repos, or starred repos, sized for hundreds of rows. Delete and remove are conveniences on what you are looking at, not cleanup or bulk-pruning tools; do not pitch or design them as such.
- Keep scope to reading plus cheap mutations because `gh` and github.com already own creation and dangerous flows; follow the mutation tiers in `docs/tui-conventions.md` > Product shape.
- Never add a delete, archive, transfer, visibility change or other repo-level destructive action to any extension; reach github.com with `enter`/`o` or `ctrl+y` instead.
- Never add in-TUI forms or text inputs that write data (titles, descriptions, topics, files); delegate content edits to `gh` (as `e` does with `gh gist edit`) or github.com.
- Keep extension-specific keys and panes local to the extension whose data needs them (filter/edit in `gh-gists`, sort/filter in `gh-repos`, sort/details/virtual lists in `gh-stars`); align grammar rather than mirroring features.
- Publish releases to thin per-extension repositories (`maoyeedy/gh-<name>`) because `gh extension install` requires a repository named `gh-<name>` with precompiled release assets.
- Treat the `gh extension install maoyeedy/gh-<name>` line in each `README.md` as end-user copy: local development installs with `just install gh-<name>`, which builds and registers the working tree and needs no published release.

## Architecture and layout

- Keep shared code under `internal/` at repo root (currently `internal/clipboard` and `internal/wheel`); keep each extension self-contained under `gh-<name>/`.
- Read `docs/architecture.md` before changing `domain`, `githubapi`, or `app` packages.
- Read `docs/tui-conventions.md` before changing any key, hint, wording, status, modal, layout, or style in any extension's `internal/tui`.
- Read `docs/testing.md` before writing, pruning, or reviewing tests.
- Follow `docs/new-extension.md` when scaffolding a new `gh-<name>` extension.
- Delegate authentication exclusively to `gh`; never store or forward tokens.
- Keep all tracked files strictly ASCII with a single trailing newline because `.githooks/pre-commit` rejects non-ASCII bytes.

## Commands and workflow

- Run `just --list` for all tasks; run `just hooks` once per clone to enable `.githooks/pre-commit` and `.githooks/commit-msg`.
- Run `just lint && just check && just hooks-check` as the final verification gate before committing.
- After changing an extension, run `just install gh-<name>` yourself so the user can test the working tree right away; never ask them to build or install.
- After a layout change, also run `just snap gh-<name>` (VHS on the real account at 160x45 and 80x24; needs `vhs` and `ttyd`) and read the last frame of each `.txt` for alignment; open the `.png` only for colour or style.
- Regenerate README images (`gh-<name>/assets/screenshot.png`) with `just readme-shots`; it filters gists and repos to public rows and sorts repos by stars, so still check each image before committing.
- Keep the golangci-lint pin in `.golangci-lint-version` (CI reads it, `just lint` enforces local parity via `just tool-check`); bump local and CI together.
- Write Conventional Commits: the type set is enforced by `.githooks/commit-msg`; the scope is freeform, preferring `gists`, `stars`, `repos`, `shared`, `docs`, `ci`, `deps`, or `just`.
- Tag releases as `gh-<name>/vX.Y.Z` (or run the Release workflow manually) to cross-compile and publish assets to `maoyeedy/gh-<name>` via `RELEASE_TOKEN`.
- Note: `gh extension install .` on Windows prints a cosmetic "no executable" warning that does not affect dispatch.

## Cross-extension TUI changes

1. Read `docs/tui-conventions.md`, every `internal/tui/keys.go`, and every `docs/agents/tui.md` before deciding a shared rule.
2. Load the `tui-design` skill before changing layout, interaction, or accessibility rules.
3. Update `docs/tui-conventions.md` first as the contract, noting any extension-local exceptions.
4. Implement across all extensions, diff the shared surface, and run `just lint && just check && just hooks-check`.

## Context7 library IDs

- `go-gh/v2` -> `/cli/go-gh`
- `charm.land/bubbletea/v2` -> `/charmbracelet/bubbletea`
- `charm.land/lipgloss/v2` -> `/charmbracelet/lipgloss`
- `golang.org/x/sync` -> `errgroup` for concurrent bulk ops
- `github.com/charmbracelet/colorprofile` -> TUI color detection (`NoTTY`)
