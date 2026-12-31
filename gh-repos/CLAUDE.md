# gh-repos

- `domain` owns `RepoRow`, `RootEntry`, and `RepoDetail`; `githubapi.Service` is read-only (no delete or archive endpoints), paginates `GET user/repos?affiliation=owner&sort=pushed&direction=desc&per_page=100` via `ghapi.ParseNextLink`, and treats HTTP 404 on `/readme` and `/contents` as empty state.
- `app.RepoService` owns `is:*` and `lang:*` filter token parsing; the filter cycle must keep `public` at index 1.
- Laid out README lines are memoized per `(repository, width)`: anything else that changes them must clear `readmeCache`, as a new theme and new details do.
- Column sort zones are `sortKey + 1`, because `ui.Table` treats `Sort: 0` as a column that cannot be sorted.
