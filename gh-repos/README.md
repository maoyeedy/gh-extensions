# gh-repos

A full-screen terminal UI for browsing and previewing your GitHub repositories.

![gh repos screenshot](https://raw.githubusercontent.com/maoyeedy/gh-extensions/master/gh-repos/assets/screenshot.png)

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

## Keybindings

| Key | Action |
|---|---|
| `up` / `k`, `down` / `j` | Move in the repo list or scroll the preview (files, then README) |
| `left` / `right` | Switch focus between repo list and preview |
| `pgup` / `pgdn` | Page up / down |
| `home` / `end` | Jump to top / bottom |
| `/` | Live-filter repos (`is:public`, `is:private`, `is:internal`, `is:archived`, `is:active`, `is:fork`, `is:source`, `lang:<name>`, or substring) |
| `s` | Cycle sort order (`pushed`, `updated`, `stars`, `name`, `language`) |
| `f` | Cycle visibility/type filter (`all`, `public`, `private`, `fork`, `archived`) |
| `p` | Show focused repository details (URL, forks, issues, branch, topics, dates) |
| `enter` / `o` | Open focused repository in your browser |
| `ctrl+y` | Copy repository URL to clipboard |
| `ctrl+r` | Refetch repositories and invalidate session cache |
| `esc` | Close overlay, focus list, or clear search/filter |
| `?` | Toggle keybindings help overlay |
| `ctrl+q` / `ctrl+c` | Quit |

## Notes

- **Requirements:** `gh` logged in (`gh auth login`); the extension uses that login and stores no tokens.
- **Large READMEs (`> 1 MB`):** GitHub's REST API truncates files over 1 MB; press `o` to open the repository in your browser.
