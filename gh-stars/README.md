# gh-stars

Interactive terminal browser for GitHub Star Lists. Uses your `gh` auth -- no tokens stored.

![gh stars screenshot](https://raw.githubusercontent.com/maoyeedy/gh-extensions/master/gh-stars/assets/screenshot.png)

## Install

```sh
gh extension install maoyeedy/gh-stars
```

Update with `gh extension upgrade stars`; remove with `gh extension remove stars`.

## Usage

Launch the TUI from an interactive terminal with no arguments or flags:

```sh
gh stars
```

Set `NO_COLOR=1` to disable terminal colors.

## Keybindings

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
| `ctrl+y` | Copy focused URL to clipboard |
| `ctrl+d` | Delete focused list, or remove focused/selected repos (`y` confirms, `n`/`esc` cancels) |
| `ctrl+r` | Refetch and invalidate session cache |
| `esc` | Close overlay, clear search/selection, or return to lists pane |
| `?` | Toggle keybindings help overlay |
| `ctrl+q` / `ctrl+c` | Quit |

## Notes

- **Requirements:** Requires `gh` authenticated with Star Lists enabled.
- **Deletions (`ctrl+d`):** Deleting a list or removing repos from a list takes effect immediately after confirmation.
- **Scope and source:** Personal daily-driver tool (read and delete/remove only), shared as-is. Source and issues live at [maoyeedy/gh-extensions](https://github.com/maoyeedy/gh-extensions).

## License

MIT
