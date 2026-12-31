# gh-stars

A full-screen terminal UI for browsing your GitHub Star Lists and removing repos from them.

![gh stars in a light terminal](https://raw.githubusercontent.com/maoyeedy/gh-extensions/master/gh-stars/assets/screenshot.png#gh-light-mode-only)
![gh stars in a dark terminal](https://raw.githubusercontent.com/maoyeedy/gh-extensions/master/gh-stars/assets/screenshot-dark.png#gh-dark-mode-only)

## Install

```sh
gh extension install maoyeedy/gh-stars
```

Update with `gh extension upgrade stars`; remove with `gh extension remove stars`.

## Usage

Run it in an interactive terminal. It is a full-screen app that takes no arguments, so it does not work in scripts or pipes.

```sh
gh stars
```

Set `NO_COLOR=1` to disable terminal colors.

## Flags

- `--version`: print the version and exit.
- `--help`: print usage and exit.

## Shortcuts

| Key | Action |
|---|---|
| `up` / `k`, `down` / `j` | Move in the focused pane |
| `left` / `right` | Switch focus between lists and repos panes |
| `pgup` / `pgdn` | Page up / down |
| `home` / `end` | Jump to top / bottom |
| `enter` | Open focused list, or open focused repo in your browser |
| `/` | Live-filter the focused pane (`esc` clears, `enter` done, `up`/`down` navigates) |
| `space` | Toggle selection for bulk remove |
| `s` | Cycle sort order |
| `p` | Show details for the focused item |
| `ctrl+y` | Copy the URL of the focused list or repository |
| `ctrl+d` | Delete focused list, or remove focused/selected repos (`y` confirms, `n`/`esc` cancels) |
| `ctrl+r` | Refetch and invalidate session cache |
| `esc` | Close overlay, clear search/selection, or return to lists pane |
| `?` | Show the shortcuts; any key closes them |
| `ctrl+q` / `ctrl+c` | Quit |

## Notes

- **Requirements:** `gh` logged in (`gh auth login`) on an account with Star Lists; the extension uses that login and stores no tokens.
- **Deleting (`ctrl+d`):** Deleting a list or removing repos from a list takes effect right after you confirm.
