# gh-extensions

My GitHub CLI (`gh`) extensions for browsing and pruning large collections of my gists, repos and stars from the terminal. Shared as-is; MIT licensed (see [LICENSE](LICENSE)).

## Extensions

| Extension | Command | What it does | Install |
|---|---|---|---|
| [gh-gists](gh-gists/README.md) | `gh gists` | Browse, search, preview, edit, and delete gists | `gh extension install maoyeedy/gh-gists` |
| [gh-repos](gh-repos/README.md) | `gh repos` | Browse, filter, sort, and preview repositories (read-only) | `gh extension install maoyeedy/gh-repos` |
| [gh-stars](gh-stars/README.md) | `gh stars` | Browse, search, sort, and prune GitHub Star Lists | `gh extension install maoyeedy/gh-stars` |

Each one opens a list on the left and a preview on the right; see its README for keys.

## Prerequisites and troubleshooting

- Install [GitHub CLI](https://cli.github.com) and log in with `gh auth login`; the extensions use that login and store no tokens. `gh auth status` shows which account they will read.
- Run them in an interactive terminal; they exit when output is piped or redirected.
- Set `NO_COLOR=1` if colors render badly.
- Update with `gh extension upgrade --all`; list what is installed with `gh extension list`.
