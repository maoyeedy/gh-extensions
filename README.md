# <img src="icon.svg" width="44" height="44" align="absmiddle" alt=""> gh-extensions

My `gh` TUI extensions for viewing my gists, repos and starred repos, with a quick delete when something has to go.

## Extensions

| Preview | Extension | What it does | Install |
|---|---|---|---|
| <img src="https://raw.githubusercontent.com/maoyeedy/gh-extensions/master/gh-gists/assets/screenshot.png#gh-light-mode-only" width="220" alt="gh-gists screenshot"><img src="https://raw.githubusercontent.com/maoyeedy/gh-extensions/master/gh-gists/assets/screenshot-dark.png#gh-dark-mode-only" width="220" alt="gh-gists screenshot"> | [gh-gists](gh-gists/README.md) | Browse, search, preview, edit, and delete gists | `gh extension install maoyeedy/gh-gists` |
| <img src="https://raw.githubusercontent.com/maoyeedy/gh-extensions/master/gh-repos/assets/screenshot.png#gh-light-mode-only" width="220" alt="gh-repos screenshot"><img src="https://raw.githubusercontent.com/maoyeedy/gh-extensions/master/gh-repos/assets/screenshot-dark.png#gh-dark-mode-only" width="220" alt="gh-repos screenshot"> | [gh-repos](gh-repos/README.md) | Browse, filter, sort, and preview repositories | `gh extension install maoyeedy/gh-repos` |
| <img src="https://raw.githubusercontent.com/maoyeedy/gh-extensions/master/gh-stars/assets/screenshot.png#gh-light-mode-only" width="220" alt="gh-stars screenshot"><img src="https://raw.githubusercontent.com/maoyeedy/gh-extensions/master/gh-stars/assets/screenshot-dark.png#gh-dark-mode-only" width="220" alt="gh-stars screenshot"> | [gh-stars](gh-stars/README.md) | Browse, search, sort, and remove from GitHub Star Lists | `gh extension install maoyeedy/gh-stars` |

## Requirements

- Install [GitHub CLI](https://cli.github.com) and log in with `gh auth login`; the extensions use that login and store no tokens. `gh auth status` shows which account they will read.
- They are full-screen terminal UIs (TUIs): run them in an interactive terminal. They take no arguments and do not work in scripts or pipes.
