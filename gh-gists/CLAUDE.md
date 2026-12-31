# gh-gists

- `domain` owns `GistRow` and `GistFile`; `githubapi.restService` paginates `GET gists?per_page=100` via `ghapi.ParseNextLink` and fetches single-gist content lazily.
- `app.GistService` owns filter and delete orchestration; `tui` invalidates the cache on `ctrl+r`, post-edit (`e`), and post-delete (`ctrl+d`).
- The visibility filter must keep `public` at index 1.
- Assembled preview lines are memoized per `(gist id, width)`: anything else that changes them must be part of the key.
- External edit (`e`) passes `--filename=<file>` for single-file gists and omits it for multi-file gists so `gh gist edit` prompts. Never pass a positional `<file>`, because it uploads a local file.
- Leave `cmd.Stdin`/`Stdout`/`Stderr` nil for `tea.ExecProcess`, or GUI editors such as `zed --wait` hang `cmd.Wait()`.
