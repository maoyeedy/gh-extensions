# gh-repos

A full-screen terminal UI for browsing and previewing your GitHub repositories.

![gh repos in a light terminal](https://raw.githubusercontent.com/maoyeedy/gh-extensions/master/gh-repos/assets/screenshot.png#gh-light-mode-only)
![gh repos in a dark terminal](https://raw.githubusercontent.com/maoyeedy/gh-extensions/master/gh-repos/assets/screenshot-dark.png#gh-dark-mode-only)

## Install

```sh
gh extension install maoyeedy/gh-repos
```

Update with `gh extension upgrade repos`; remove with `gh extension remove repos`.

## Usage

Run it in an interactive terminal. It is a full-screen app that takes no arguments, so it does not work in scripts or pipes.

```sh
gh repos
```

Set `NO_COLOR=1` to disable ANSI styling and syntax highlighting colors.

## Flags

- `--version`: print the version and exit.
- `--help`: print usage and exit.

## Shortcuts

| Key | Action |
|---|---|
| `up` / `k`, `down` / `j` | Move in the repo list or scroll the files and the README |
| `left` / `right` | Switch focus between repo list and preview |
| `pgup` / `pgdn` | Page up / down |
| `home` / `end` | Jump to top / bottom |
| `/` | Live-filter repos (`is:public`, `is:private`, `is:internal`, `is:archived`, `is:active`, `is:fork`, `is:source`, `lang:<name>`, or substring) |
| `s` | Cycle sort order (`pushed`, `updated`, `stars`, `name`, `language`) |
| `f` | Cycle visibility/type filter (`all`, `public`, `private`, `fork`, `archived`) |
| `p` | Show focused repository details (URL, forks, issues, branch, topics, dates) |
| `enter` / `o` | Open focused repository in your browser |
| `ctrl+y` | Copy the URL of the repository |
| `ctrl+r` | Refetch repositories and invalidate session cache |
| `esc` | Close overlay, focus list, or clear search/filter |
| `?` | Show the shortcuts; any key closes them |
| `ctrl+q` / `ctrl+c` | Quit |

## Notes

- **Requirements:** `gh` logged in (`gh auth login`); the extension uses that login and stores no tokens.
