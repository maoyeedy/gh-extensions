# gh-extensions monorepo

Monorepo for personal daily-driver `gh` CLI extensions (`gh-gists`, `gh-repos`, `gh-stars`) sharing one Go module, CI, and TUI grammar.

## Product

- Treat every extension as a viewer first, sized for hundreds of rows. Delete and remove are conveniences on the item in view; do not pitch or design them as cleanup or bulk-pruning tools.
- Never add a delete, archive, transfer, visibility change or other repo-level destructive action to any extension; reach github.com with `enter`/`o` or `ctrl+y` instead.
- Never add in-TUI forms or text inputs that write data (titles, descriptions, topics, files); delegate content edits to `gh` (as `e` does with `gh gist edit`) or github.com.
- Follow the mutation tiers in `docs/tui/README.md` > Product shape before adding any key that changes data.
- Keep extension-specific keys and panes local to the extension whose data needs them; align grammar rather than mirroring features.

## Architecture

- Keep shared zero-domain packages under `internal/` at repo root; keep each extension self-contained under `gh-<name>/`.
- `internal/ui` is the farm's design kit, a copy that no one edits here: change `kit/ui` in the farm and run `just ui-kit` there. `internal/tuikit` holds only what the three apps share beyond the kit (bindings, paste sanitation, toast timing, ANSI helpers), with no colours or styles; every colour role comes from `ui.Theme`.
- Follow the farm's `reference/design.md` for the look, colour roles, layout and wording; `docs/tui/*.md` hold only what is particular to these apps.
- Delegate authentication exclusively to `gh`; never store or forward tokens.
- Keep all tracked files strictly ASCII with a single trailing newline; write UI glyphs as Go `\uXXXX` escapes.

## Workflow

- Run `just gate` before committing: test, build, and the TUI hierarchy check, reporting every failure instead of stopping at the first. It does not lint, so run `just lint` (autofix) too.
- After changing an extension, run `just install gh-<name>` yourself so the user can test the working tree right away; never ask them to build or install. Its "no executable" warning on Windows is harmless.
- After a layout change, run `just snap gh-<name>` (`--theme latte|mocha`) and read the text frame, which shows the user's real account; open the `.png` for colour or style.
- After a change the README pictures show, run `just readme-shots`: it uses invented data in light and dark. Never commit a picture of the real account.
- Keep the `go` line in `go.mod` at or below the Go that the Nix hosts' nixpkgs carries, because `GOTOOLCHAIN=auto` otherwise downloads a newer toolchain into the module cache on every Nix host. On Windows match it with `scoop install go@<version>`, which `scoop update -a` leaves alone.
- Prefer the commit scopes `gists`, `stars`, `repos`, `shared`, `docs`, `ci`, `deps`, `just`.

## Releases

- Tag `gh-<name>/vX.Y.Z` to cross-compile and publish (running the Release workflow by hand is a dry run of all three) to `maoyeedy/gh-<name>` with `RELEASE_TOKEN`. The thin repositories exist because `gh extension install` needs a repository named `gh-<name>` with release assets.
- The `gh extension install maoyeedy/gh-<name>` lines in the READMEs are for end users; local development uses `just install`.

## Cross-extension TUI changes

1. Read the farm's `reference/design.md`, `docs/tui/README.md`, the topic doc, every `gh-*/internal/tui/keys.go` and every `gh-*/CLAUDE.md` before deciding a shared rule.
2. Update the topic doc first as the contract, noting any extension-local exceptions.
3. Implement across all extensions, diff the shared surface, and look at light and dark captures before calling a visual change done.

## Context7 library IDs

- `go-gh/v2` -> `/cli/go-gh`
- `charm.land/bubbletea/v2` -> `/charmbracelet/bubbletea`
- `charm.land/lipgloss/v2` -> `/charmbracelet/lipgloss`
