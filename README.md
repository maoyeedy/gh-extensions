# gh-extensions

Personal GitHub CLI (`gh`) TUI extensions for browsing and pruning large collections from the terminal.

## Extensions

| Extension | Command | Description | Install |
|---|---|---|---|
| [gh-gists](gh-gists/README.md) | `gh gists` | Browse, search, preview, edit, and delete gists | `gh extension install maoyeedy/gh-gists` |
| [gh-repos](gh-repos/README.md) | `gh repos` | Browse, filter, sort, and preview repositories (read-only) | `gh extension install maoyeedy/gh-repos` |
| [gh-stars](gh-stars/README.md) | `gh stars` | Browse, search, sort, and prune GitHub Star Lists | `gh extension install maoyeedy/gh-stars` |

## Design

- Two-pane alternate-screen TUIs built with Bubble Tea v2 and Lip Gloss v2: a list on the left and a detail view on the right.
- Read and delete only (`gh-repos` is read-only): creation flows and irreversible repo actions belong to `gh` and `github.com`.
- Delegates authentication entirely to `gh` (`gh auth status`) with no stored tokens, and respects `NO_COLOR`.

## Scope

These are personal daily-driver tools shared open source as-is. Prebuilt binaries are published to each `maoyeedy/gh-<name>` distribution repository via `gh extension install`.

## Development

Requires Go, `just`, and `golangci-lint`. Run `just --list` for all workspace recipes.

- Run `just hooks` once per clone to enable `.githooks/pre-commit` and `.githooks/commit-msg`.
- Run `just check` to execute tests, `go vet`, and builds for every extension.
- Run `just tool-check` to confirm local `go` and `golangci-lint` match the versions CI pins.
- Run `just install <ext>` (for example `just install gh-stars`, or `just install all`) to build and re-register a local extension; `just install` alone lists which ones are registered.
- Push a `gh-<name>/vX.Y.Z` tag (or trigger the Release workflow manually) to cross-compile and publish a release to `maoyeedy/gh-<name>`.

## License

[MIT](LICENSE)
