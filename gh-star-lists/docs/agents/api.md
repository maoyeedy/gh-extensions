# API and App Guide

Applies when working in `internal/domain`, `internal/githubapi`, or `internal/app`.

## Code Review Checklist

- [ ] New GraphQL query? Paginate with `Pager[T]` (not raw `HasNextPage` loop); `ctx.Err()` guard in fetch closure
- [ ] New service method? Add to `Service` + `lazyService` + `cacheService` + `RetryService` + all `fakeService` impls
- [ ] New app service method? Add to `StarListService`
- [ ] New domain type? Place in `internal/domain`; ensure zero internal imports
- [ ] New error condition? Add to `domain/errors.go`; normalize in `githubapi/errors.go`
- [ ] New view-model field? Add to `RepoRow`/`ListRow` in `domain/rows.go`; populate in `tui` row constructors
- [ ] Cross-cutting concern? Service decorator: wrap `Service`, implement `Service`, wire into `NewProductionService`
- [ ] Bulk operation? `errgroup.SetLimit(5)` + `atomic.Int64` + `sync.Mutex`
- [ ] New cache? Test hit + miss; verify value varies; confirm receiver propagates; limited fetches are served, never stored
- [ ] Uses `Repository.StarredAt` for list repos? Enrich via `githubapi.MergeStarredAt` -- Star List items don't populate it
- [ ] Shared logic extracted to `githubapi`/`humanize`/neutral package before duplicating across packages?

## Pitfalls & Conventions

- Import `domain` for types (`StarList`, `Repository`, `RepoRow`); import `githubapi` only for `Service` interface and constructors.
- No string matching for errors. Use `errors.Is(err, domain.ErrAuth)` / `errors.As`.
- New paginated GraphQL queries use `Pager[T]` with a fetch closure returning `(nodes []T, pageInfo, error)`. No raw `HasNextPage` loops.
- Cross-cutting logic uses the Service decorator pattern (`cacheService -> lazyService -> RetryService -> graphQLService`), not inline in `graphql_service.go`.
- Cache invalidation: write ops call `invalidateAll()` or update targeted cache maps in `githubapi` only.
- Starred timestamps: Star List `items` repos lack viewer star time. Use `githubapi.MergeStarredAt` from `ListStarredRepositories` when rendering `Starred:` or sorting by starred time.
- Topics: `Repository.Topics` is `[]string` (`json:"-"`).
- Bulk ops: `errgroup.SetLimit(5)` + `atomic.Int64`. Check `ctx.Err()` at pagination and batch tops.
