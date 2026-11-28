# gh-repos

Interactive terminal browser for your GitHub repositories. Uses your `gh` auth -- no tokens stored.

## Install

```sh
gh extension install maoyeedy/gh-repos
```

## Usage

Launch the TUI from an interactive terminal with no arguments or flags:

```sh
gh repos
```

Set `NO_COLOR=1` to disable ANSI styling and syntax highlighting colors.

## Keybindings

| Key | Action |
|---|---|
| `up` / `k`, `down` / `j` | Move in the repo list or scroll preview |
| `left` / `right` | Switch focus between repo list and preview |
| `pgup` / `pgdn` | Page up / down |
| `home` / `end` | Jump to top / bottom |
| `tab` / `shift+tab` | Switch between Files and README preview tabs |
| `enter` | Toggle fullscreen preview reader (opens README when present) |
| `/` | Live-filter repos (`is:public`, `is:private`, `is:internal`, `is:archived`, `is:active`, `is:fork`, `is:source`, `lang:<name>`, or substring) |
| `space` | Toggle selection for bulk delete |
| `s` | Cycle sort order (`pushed`, `updated`, `stars`, `name`, `language`) |
| `f` | Cycle visibility/type filter (`all`, `public`, `private`, `archived`, `fork`) |
| `o` | Open focused repository in your browser |
| `ctrl+y` | Copy repository URL to clipboard |
| `ctrl+d` | Delete focused or selected repository(s) (`y` confirms, `n`/`esc` cancels) |
| `ctrl+r` | Refetch repositories and invalidate session cache |
| `esc` | Exit fullscreen, close overlay, focus list, clear search/filter, or clear selection |
| `?` | Toggle keybindings help overlay |
| `ctrl+q` / `ctrl+c` | Quit |

## Notes

- **Preview tabs:** Shows the rendered README when available and falls back to the repository root file listing when no README exists.
- **Large READMEs (`> 1 MB`):** GitHub's REST API truncates files over 1 MB; press `o` to open the repository in your browser.
- **Deletions (`ctrl+d`):** Calls `DELETE /repos/{owner}/{repo}` directly after confirmation and cannot be undone.
- **Scope and source:** Personal daily-driver tool (read and delete only), shared as-is. Source and issues live at [maoyeedy/gh-extensions](https://github.com/maoyeedy/gh-extensions).

## License

MIT
