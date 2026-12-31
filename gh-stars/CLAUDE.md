# gh-stars

- `domain` owns `StarList`, `Repository`, `PageInfo`, `RepoRow`, `ListRow`, and `Repository.Topics` (`[]string`, `json:"-"`).
- `githubapi` uses GraphQL `Pager[T]` (not a raw `HasNextPage` loop) and lazily constructs the `go-gh` client via `auth.DefaultHost()`; `app.StarListService` orchestrates `ListUnlistedRepos` and `BulkUpdateRepositoryLists`.
- Cache invariant: limited fetches (`ListOptions.Limit > 0`) are served but never stored; write ops call `invalidateAll()` or update targeted cache maps inside `githubapi`.
- Star List `items` omit viewer star time: enrich via `githubapi.MergeStarredAt` from `ListStarredRepositories` before rendering `Starred:` or sorting by starred time.
- Only `Unlisted` is a virtual list (`StarList.IsVirtual`): guard mutations with `canMutate(list)`; never add `All Starred`.
- Layout: one field on row 0 whose placeholder/query follows the focused pane (`Search lists` or `Search repositories`); narrow left list (28 cols, 30 from 100) and wide right list; left columns `List`, `Repositories`; right columns `Repository` (owner muted), `Language`, `Stars` (muted). Below 72 columns the focused pane fills the width. `calcPaneGeometry` is gone; `layout()` in `draw.go` owns geometry.
- Sort arrows live in the column titles; `s` cycles all keys; keys without a column (`added`, `pushed`, `starred`) use the rightmost column header and show ages.
- Marked repos add the `[x]` column only while marked; selection belongs to its list and freezes list focus.
- `-tags demo` builds a stand-in service with invented star lists and repos for README captures.
