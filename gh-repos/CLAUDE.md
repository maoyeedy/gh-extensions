# gh-repos

- `domain` owns `RepoRow`, `RootEntry`, and `RepoDetail`; `githubapi.Service` is read-only (no delete or archive endpoints), paginates `GET user/repos?affiliation=owner&sort=pushed&direction=desc&per_page=100` via `ghapi.ParseNextLink`, and treats HTTP 404 on `/readme` and `/contents` as empty state.
- `app.RepoService` owns `is:*` and `lang:*` filter token parsing; `f` and the filter button cycle `all` -> `public` -> `private` -> `fork` -> `archived` (index 1 must stay `public`).
- List columns are `Repository`, `Visibility`, `Stars`, `Pushed`; `Visibility` shows only `Private`/`Internal`, `Public` is blank; stars are muted text, no glyph. Columns drop from the least useful.
- Details show title, description, one facts line (visibility, language, license, size, fork/archived), buttons `Open`/`Copy URL`, a rule and the root file tree only. Directories are Strong; README content is never inlined.
- `p` keeps a read-only repo-details dialog (`modalRepoDetail`) with URL, forks, issues, branch, language, license, homepage, topics and dates; `p`/`esc` or a click closes it.
- `s` cycles `pushed` -> `updated` -> `stars` -> `name` -> `language`; a key without a column shows its name as the header of the last column. Clicking a column title sorts.
- `-tags demo` builds a stand-in service with invented repositories for README captures.
