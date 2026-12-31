# gh-gists

- `domain` owns `GistRow` and `GistFile`; `githubapi.restService` paginates `GET gists?per_page=100` via `ghapi.ParseNextLink` and fetches single-gist content lazily.
- `app.GistService` owns filter and delete orchestration; `tui` invalidates the cache on `ctrl+r`, post-edit (`e`), and post-delete (`ctrl+d`).
- Visibility filter (`f` and the filter button) cycles `all` -> `public` -> `secret` (index 1 must stay `public`).
- List columns are `Gist`, `Visibility`, `Updated`; `Visibility` shows only `Secret` (muted), blank for public; details states visibility in full with files/size and buttons `Open`, `Copy URL`, `Edit`.
- Preview is one scroll: single-file gists render bare, multi-file gists stack files under a Strong filename section rule, and `> 1 MB` truncated files show an inline banner with `o` to open the browser. Assembled lines are memoized per `(gist id, width)`.
- External edit (`e`) passes `--filename=<file>` for single-file gists and omits it for multi-file gists so `gh gist edit` prompts; never pass positional `<file>` (uploads a local file) and leave `cmd.Stdin`/`Stdout`/`Stderr` nil for `tea.ExecProcess` so GUI editors such as `zed --wait` do not hang `cmd.Wait()`.
- `-tags demo` builds a stand-in service with invented gists for README captures.
