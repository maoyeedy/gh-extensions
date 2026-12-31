# gh-extensions monorepo

Monorepo for personal daily-driver `gh` CLI extensions (`gh-gists`, `gh-repos`, `gh-stars`) sharing one Go module, CI, and TUI grammar.

## Product

- Treat every extension as a viewer first: a fast two-pane scanner (search field on top, table below, details beside or below) for your own gists, repos, or starred repos, sized for hundreds of rows. Delete and remove are conveniences on what you are looking at, not cleanup or bulk-pruning tools; do not pitch or design them as such.
- Keep scope to reading plus cheap mutations because `gh` and github.com already own creation and dangerous flows; follow the mutation tiers in `docs/tui/README.md` > Product shape.
- Never add a delete, archive, transfer, visibility change or other repo-level destructive action to any extension; reach github.com with `enter`/`o` or `ctrl+y` instead.
- Never add in-TUI forms or text inputs that write data (titles, descriptions, topics, files); delegate content edits to `gh` (as `e` does with `gh gist edit`) or github.com.
- Keep extension-specific keys and panes local to the extension whose data needs them (filter/edit in `gh-gists`, sort/filter/details in `gh-repos`, sort/details/virtual lists in `gh-stars`); align grammar rather than mirroring features.
- Publish releases to thin per-extension repositories (`maoyeedy/gh-<name>`) because `gh extension install` requires a repository named `gh-<name>` with precompiled release assets.
- Treat the `gh extension install maoyeedy/gh-<name>` line in each `README.md` as end-user copy: local development installs with `just install gh-<name>`, which builds and registers the working tree and needs no published release.

## Architecture and layout

- Keep shared zero-domain packages under `internal/` at repo root (`clipboard`, `wheel`, `humanize`, `highlight`, `gherrors`, `ghapi`, `tuikit`, `ui`); keep each extension self-contained under `gh-<name>/`.
- `internal/ui` is the farm's design kit (copied from `kit/ui` with `bun scripts/ui-kit.ts` from the farm; never edit the copy). `internal/tuikit` is only what the three apps share beyond the kit: bindings, paste sanitation, toast timing and ANSI helpers the kit does not carry. No colours or styles live in tuikit; every colour role comes from `ui.Theme`.
- Follow the farm's `reference/design.md` for the look, colour roles, layout and wording; `docs/tui/*.md` hold only what is particular to these apps.
- Delegate authentication exclusively to `gh`; never store or forward tokens.
- Keep all tracked files strictly ASCII with a single trailing newline.

## Commands and workflow

- Run `just --list` for all tasks.
- Run `just gate` as the final verification gate before committing: test, build, and the TUI hierarchy check, reporting every failure instead of stopping at the first. `just lint` (autofix) and `just check` are the cheap mid-work shortcuts.
- After changing an extension, run `just install gh-<name>` yourself so the user can test the working tree right away; never ask them to build or install.
- After a layout change, run `just snap gh-<name>` (VHS; set `--theme latte|mocha`; VHS does not report colours so the script sets `TUI_COLORS` and waits for the search placeholder) and read the frame; open the `.png` only for colour or style.
- Regenerate README images (`gh-<name>/assets/screenshot.png` and `screenshot-dark.png`) with `just readme-shots`; it builds each app with `-tags demo` (invented fixtures, no real account) and captures light and dark. Never commit a picture of the real account.
- Go is pinned by the `go` line in `go.mod`. Keep that line at or below the Go that the Nix hosts' nixpkgs carries (nixos-26.11 has 1.27.4), because `GOTOOLCHAIN=auto` downloads a newer toolchain into the module cache on every Nix host otherwise, and match it on Windows with `scoop install go@<version>`: scoop keeps an `@version` install without `scoop hold` (`update -a` skips it, only `update -f go` returns to the bucket HEAD).
- golangci-lint runs via `go tool golangci-lint` (the `tool` directive in `go.mod` pins the version). No separate pin file, no PATH install needed.
- Write Conventional Commits: the scope is freeform, preferring `gists`, `stars`, `repos`, `shared`, `docs`, `ci`, `deps`, or `just`.
- Tag releases as `gh-<name>/vX.Y.Z` (or run the Release workflow manually) to cross-compile and publish assets to `maoyeedy/gh-<name>` via `RELEASE_TOKEN`.
- Note: `gh extension install .` on Windows prints a cosmetic "no executable" warning that does not affect dispatch.

## Cross-extension TUI changes

1. Read `reference/design.md` in the farm, `docs/tui/README.md`, the relevant `docs/tui/*.md` topic doc, every `gh-*/internal/tui/keys.go`, and every `gh-*/CLAUDE.md` before deciding a shared rule.
2. Update the relevant `docs/tui/*.md` doc first as the contract, noting any extension-local exceptions.
3. Implement across all extensions, diff the shared surface, and run `just gate`; look at light and dark captures before calling a visual change done.

## Context7 library IDs

- `go-gh/v2` -> `/cli/go-gh`
- `charm.land/bubbletea/v2` -> `/charmbracelet/bubbletea`
- `charm.land/lipgloss/v2` -> `/charmbracelet/lipgloss`
- `golang.org/x/sync` -> `errgroup` for concurrent bulk ops
- `github.com/charmbracelet/colorprofile` -> TUI color detection (`NoTTY`)
