# gh-gists

A full-screen terminal UI for browsing, previewing, editing and deleting your GitHub gists.

![gh gists in a light terminal](https://raw.githubusercontent.com/maoyeedy/gh-extensions/master/gh-gists/assets/screenshot.png#gh-light-mode-only)
![gh gists in a dark terminal](https://raw.githubusercontent.com/maoyeedy/gh-extensions/master/gh-gists/assets/screenshot-dark.png#gh-dark-mode-only)

## Install

```sh
gh extension install maoyeedy/gh-gists
```

Update with `gh extension upgrade gists`; remove with `gh extension remove gists`.

## Usage

Run it in an interactive terminal. It is a full-screen app that takes no arguments, so it does not work in scripts or pipes.

```sh
gh gists
```

Set `NO_COLOR=1` to disable ANSI styling and syntax highlighting colors.

## Flags

- `--version`: print the version and exit.
- `--help`: print usage and exit.

## Shortcuts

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
| `c` | Copy the content of a file; a gist with several files asks which one |
| `ctrl+y` | Copy the URL of the gist |
| `ctrl+d` | Delete the focused gist or the selected ones (`y` confirms, `n`/`esc` cancels) |
| `ctrl+r` | Refetch gists and invalidate session cache |
| `esc` | Close overlay, focus list, clear search/filter, or clear selection |
| `?` | Show the shortcuts; any key closes them |
| `ctrl+q` / `ctrl+c` | Quit |

## Notes

- **Requirements:** `gh` logged in (`gh auth login`); the extension uses that login and stores no tokens.
- **Large files (`> 1 MB`):** GitHub's REST API truncates files over 1 MB; press `o` to open the full gist in your browser.
- **Editing (`e`):** Launches your configured `gh` editor (`$EDITOR` or `gh config get editor`).
- **Deleting (`ctrl+d`):** Takes effect right after you confirm and cannot be undone.
