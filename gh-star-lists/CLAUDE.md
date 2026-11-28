# gh-star-lists Guidelines

## Architecture Invariants

- `internal/domain` is the zero-dependency leaf owning `StarList`, `Repository`, `PageInfo`, typed errors, and view-model rows (`RepoRow`, `ListRow`); nothing in `internal/` may import upward.
- `githubapi.Service` is the sole API boundary; `app` and `tui` never call GraphQL directly.
- `internal/app.StarListService` orchestrates multi-step use cases (`ListUnlistedRepos`, `BulkUpdateRepositoryLists`); `tui` delegates multi-call workflows to `app`.
- `internal/tui` owns Lip Gloss v2 rendering and uses `domain` view-model rows (`RepoRow`, `ListRow`).
- `githubapi` normalizes errors via `normalizeError` into `domain.ErrAuth`, `domain.ErrNotFound`, and `domain.ErrRateLimited`; never use string-based error detection.
- Maintain the decorator chain `cacheService -> lazyService -> RetryService -> graphQLService` with cache outermost so TUI reaches the real `Invalidate()`.
- `NewProductionService` lazily constructs the `go-gh` GraphQL client (`GH_HOST` resolved via `auth.DefaultHost()`); cache decisions stay in `githubapi`.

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

## Split-File Discipline

- Check existing split files before adding to a large file; if none covers the theme and the addition exceeds ~100 lines, create `<pkg>_<theme>.go` and keep test files split by theme alongside source files.

## Agent References

- `docs/agents/api.md` -- `internal/domain`, `internal/githubapi`, `internal/app` workflows, pitfalls, and review checklist.
- `docs/agents/tui.md` -- `internal/tui` layout, virtual lists, modals, and extension-local deltas from `../TUI-CONVENTIONS.md`.
- `docs/agents/testing.md` -- test rules, fake/fixture contracts, and verification workflow.
