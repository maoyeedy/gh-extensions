# gh-gists

Interactive terminal browser for your GitHub gists. Uses your `gh` auth -- no tokens stored.

![gh gists screenshot](https://raw.githubusercontent.com/maoyeedy/gh-extensions/master/gh-gists/assets/screenshot.png)

## Install

```sh
gh extension install maoyeedy/gh-gists
```

Update with `gh extension upgrade gists`; remove with `gh extension remove gists`.

## Usage

Launch the TUI from an interactive terminal with no arguments or flags:

```sh
gh gists
```

Set `NO_COLOR=1` to disable ANSI styling and syntax highlighting colors.

## Keybindings

| Key | Action |
|---|---|
| `up` / `k`, `down` / `j` | Move in the gist list or scroll the preview (all files stacked) |
| `left` / `right` | Switch focus between gist list and file preview |
| `pgup` / `pgdn` | Page up / down |
| `home` / `end` | Jump to top / bottom |
| `/` | Live-filter gists (`esc` clears, `enter` done, `up`/`down` navigates) |
| `space` | Toggle selection for bulk delete |
| `f` | Cycle visibility filter (`all`, `public`, `secret`) |
| `e` | Edit via `gh gist edit` (prompts for the file in multi-file gists) |
| `enter` / `o` | Open focused gist in your browser |
| `ctrl+y` | Copy gist URL to clipboard |
| `ctrl+d` | Delete focused or selected gist(s) (`y` confirms, `n`/`esc` cancels) |
| `ctrl+r` | Refetch gists and invalidate session cache |
| `esc` | Close overlay, focus list, clear search/filter, or clear selection |
| `?` | Toggle keybindings help overlay |
| `ctrl+q` / `ctrl+c` | Quit |

## Notes

- **Requirements:** `gh` installed and authenticated (`gh auth login`); run from an interactive terminal.
- **Large files (`> 1 MB`):** GitHub's REST API truncates files over 1 MB; press `o` to open the full gist in your browser.
- **Editing (`e`):** Launches your configured `gh` editor (`$EDITOR` or `gh config get editor`).
- **Deletions (`ctrl+d`):** Calls `DELETE /gists/{id}` directly after confirmation and cannot be undone.
- **Scope and source:** Personal daily-driver tool (read, edit via `gh`, and delete only), shared as-is. Source and issues live at [maoyeedy/gh-extensions](https://github.com/maoyeedy/gh-extensions).

## License

MIT
