# gh-gists

- `domain` owns `GistRow` and `GistFile`; `githubapi.restService` paginates `GET gists?per_page=100` via `ghapi.ParseNextLink` and fetches single-gist content lazily.
- `app.GistService` owns filter and delete orchestration; `tui` invalidates the cache on `ctrl+r`, post-edit (`e`), and post-delete (`ctrl+d`).
- Visibility filter (`f`) cycles `all` -> `public` -> `secret` (index 1 must stay `public` because `scripts/readme-shots.sh` sends `f`).
- Preview is one scroll: single-file gists render bare, multi-file gists stack files under `<filename> \u2500\u2500\u2500` (`tuikit.RenderSectionRule`), and `> 1 MB` truncated files show an inline banner with `o` to open in the browser.
- List rows show title plus flush-right `public`/`secret` (`minListVisWidth = 34`); right-pane title renders flush-left bold (`stylePaneTitle`) when unfocused and `tuikit.FocusGlyph` + bold cyan when focused.
- External edit (`e`) passes `--filename=<file>` for single-file gists and omits it for multi-file gists so `gh gist edit` prompts; never pass positional `<file>` (uploads a local file) and leave `cmd.Stdin`/`Stdout`/`Stderr` nil for `tea.ExecProcess` so GUI editors such as `zed --wait` do not hang `cmd.Wait()`.
