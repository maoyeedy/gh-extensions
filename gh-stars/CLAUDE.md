# gh-stars Guidelines

## Extension Invariants

- Follow `../docs/architecture.md` (`internal/domain` owns `StarList`, `Repository`, `PageInfo`, `RepoRow`, `ListRow`, and typed errors; `githubapi.Service` is the sole GraphQL boundary).
- `internal/app.StarListService` orchestrates multi-step use cases (`ListUnlistedRepos`, `BulkUpdateRepositoryLists`).
- Maintain the decorator chain `cacheService -> lazyService -> RetryService -> graphQLService` with cache outermost; `NewProductionService` lazily constructs the `go-gh` GraphQL client (`GH_HOST` resolved via `auth.DefaultHost()`).

## Package Map

| Package | Owns | Does Not Own |
|---|---|---|
| `main` | Entrypoint, TTY check, TUI wiring | Logic, API calls, rendering |
| `domain` | Core types, typed errors, `RepoRow`/`ListRow` | API calls, rendering |
| `app` | Multi-step use-case orchestration (`ListUnlistedRepos`, `BulkUpdateRepositoryLists`) | Rendering, API protocol |
| `githubapi` | GraphQL, pagination, caching, retry, mutations, error normalization | Business logic, rendering |
| `tui` | Bubble Tea v2 responsive list/repo browser, keys, sort, rendering | API calls |
| `search` | Tokenized fuzzy search for lists and repos | API calls, rendering |
| `humanize` | `ShortAge`, `FormatStars` | API calls, styling |

## Agent References

- `docs/agents/api.md` -- GraphQL `Pager[T]`, `StarredAt` enrichment, and extension-local checklist.
- `docs/agents/tui.md` -- virtual `Unlisted` list, viewport offsets, and deltas from `../docs/tui-conventions.md`.
