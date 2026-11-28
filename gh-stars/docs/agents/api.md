# API and App Guide

Applies when working in `internal/domain`, `internal/githubapi`, or `internal/app` (alongside `../../docs/architecture.md`).

## Code Review Checklist

- [ ] New GraphQL query? Paginate with `Pager[T]` (not raw `HasNextPage` loop); `ctx.Err()` guard in fetch closure
- [ ] New service method? Add to `Service` + `lazyService` + `cacheService` + `RetryService` + all `fakeService` impls
- [ ] New app service method? Add to `StarListService`
- [ ] New view-model field? Add to `RepoRow`/`ListRow` in `domain/rows.go`; populate in `tui` row constructors
- [ ] New cache? Test hit + miss; verify value varies; confirm receiver propagates; limited fetches are served, never stored
- [ ] Uses `Repository.StarredAt` for list repos? Enrich via `githubapi.MergeStarredAt` -- Star List items don't populate it

## Pitfalls & Conventions

- Import `domain` for types (`StarList`, `Repository`, `RepoRow`); import `githubapi` only for `Service` interface and constructors.
- Cache invalidation: write ops call `invalidateAll()` or update targeted cache maps in `githubapi` only.
- Starred timestamps: Star List `items` repos lack viewer star time. Use `githubapi.MergeStarredAt` from `ListStarredRepositories` when rendering `Starred:` or sorting by starred time.
- Topics: `Repository.Topics` is `[]string` (`json:"-"`).
