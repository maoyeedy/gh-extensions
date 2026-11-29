# gh-stars

- `domain` owns `StarList`, `Repository`, `PageInfo`, `RepoRow`, `ListRow`, and `Repository.Topics` (`[]string`, `json:"-"`).
- `githubapi` uses GraphQL `Pager[T]` (not a raw `HasNextPage` loop) and lazily constructs the `go-gh` client via `auth.DefaultHost()`; `app.StarListService` orchestrates `ListUnlistedRepos` and `BulkUpdateRepositoryLists`.
- Cache invariant: limited fetches (`ListOptions.Limit > 0`) are served but never stored; write ops call `invalidateAll()` or update targeted cache maps inside `githubapi`.
- Star List `items` omit viewer star time: enrich via `githubapi.MergeStarredAt` from `ListStarredRepositories` before rendering `Starred:` or sorting by starred time.
- Only `Unlisted` is a virtual list (`StarList.IsVirtual`): guard mutations with `canMutate(list)` and load through `app.StarListService.ListUnlistedRepos`; never add `All Starred`.
- Layout & panes: `calcPaneGeometry` fixes `listPaneWidth = 24`; repo rows keep `repoMinNameWithUX = 30` before hiding stars/language (stars appear from ~66 cols); `listPaneH()` and `repoPaneH()` subtract `headingRows = 4` (search replaces the rule row in-place); star tiers use `<100` (`stylePaneSubtitle`), `100-999` (`styleRepoStars`), `>=1000` (`styleRepoStarsHigh`).
- Cycled `iota` blocks (`sort.go`) end with `<Prefix>End` and wrap with `% int(<Prefix>End)`; identity tags (`modalKind`, `pane`) carry no sentinel.
- `internal/search` owns tokenized fuzzy search: hoist `editPrev`/`editCurr` `[]int` outside loops and reuse via `growIntSlice`.
- Test invariants: list fakes must honor `domain.ListOptions.Limit` like `Pager`; never compute test expectations with `clampInt`, `repoPaneH`, or `applyLimit`; inject `RetryService.sleep`, `tui.Options.Now`, and `tui.Options.Tick`.
