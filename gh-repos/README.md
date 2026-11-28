# gh-repos

Interactive terminal browser for your GitHub repositories. Uses your `gh` auth -- no tokens stored.

![gh repos screenshot](https://raw.githubusercontent.com/maoyeedy/gh-extensions/master/gh-repos/assets/screenshot.png)

## Install

```sh
gh extension install maoyeedy/gh-repos
```

Update with `gh extension upgrade repos`; remove with `gh extension remove repos`.

## Usage

Launch the TUI from an interactive terminal with no arguments or flags:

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
| `f` | Cycle visibility/type filter (`all`, `public`, `private`, `archived`, `fork`) |
| `enter` / `o` | Open focused repository in your browser |
| `ctrl+y` | Copy repository URL to clipboard |
| `ctrl+r` | Refetch repositories and invalidate session cache |
| `esc` | Close overlay, focus list, or clear search/filter |
| `?` | Toggle keybindings help overlay |
| `ctrl+q` / `ctrl+c` | Quit |

## Notes

- **Requirements:** `gh` installed and authenticated (`gh auth login`); run from an interactive terminal.
- **Preview:** Shows the repository root file listing with the README below it when one exists; scroll the preview pane to read on.
- **Large READMEs (`> 1 MB`):** GitHub's REST API truncates files over 1 MB; press `o` to open the repository in your browser.
- **Read-only:** No delete or archive. Press `enter`/`o` (or copy the URL with `ctrl+y`) and do irreversible actions on github.com.
- **Scope and source:** Personal daily-driver tool (read-only), shared as-is. Source and issues live at [maoyeedy/gh-extensions](https://github.com/maoyeedy/gh-extensions).

## License

MIT
