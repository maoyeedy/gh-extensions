# gh-stars

- `domain` owns `StarList`, `Repository`, `PageInfo`, `RepoRow`, `ListRow`, and `Repository.Topics` (`[]string`, `json:"-"`).
- `githubapi` uses GraphQL `Pager[T]` (not a raw `HasNextPage` loop) and lazily constructs the `go-gh` client via `auth.DefaultHost()`; `app.StarListService` orchestrates `ListUnlistedRepos` and `BulkUpdateRepositoryLists`.
- Cache invariant: limited fetches (`ListOptions.Limit > 0`) are served but never stored; write ops call `invalidateAll()` or update targeted cache maps inside `githubapi`.
- Star List `items` omit viewer star time: enrich via `githubapi.MergeStarredAt` from `ListStarredRepositories` before rendering `Starred` or sorting by starred time.
- Only `Unlisted` is a virtual list (`StarList.IsVirtual`): guard mutations with `canMutate(list)`; never add `All Starred`.
- `layout()` in `draw.go` owns the geometry: the list pane has a fixed width (28 columns, 30 from 100), which the kit's `LayoutSpec` cannot express, so only the right pane is set by hand.
