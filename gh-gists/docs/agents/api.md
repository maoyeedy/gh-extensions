# API and App Guide

Applies when working in `internal/domain`, `internal/githubapi`, or `internal/app`.

## Code Review Checklist

- [ ] New REST endpoint? Paginate `GET /gists?per_page=100` via `Link` header; honor `ctx.Err()` before each page
- [ ] New service method? Add to `Service` + `lazyService` + `cacheService` + `retryService` + all fakes
- [ ] New domain type? Place in `internal/domain`; ensure zero internal imports
- [ ] New error condition? Add to `domain/errors.go`; normalize in `githubapi`
- [ ] Bulk operation? `golang.org/x/sync/errgroup` with bounded concurrency + per-ID result collection
- [ ] Cache invalidation? Expose `Invalidate()` and call on `ctrl+r`, post-edit, and post-delete

## Pitfalls & Conventions

- Import `domain` for types (`GistRow`, `GistFile`); import `githubapi` only for `Service` interface and constructors.
- Filter and delete orchestration belong in `internal/app`.
- No string matching for errors. Use `errors.Is(err, domain.ErrAuth)` / `errors.As`.
- Cross-cutting logic uses the Service decorator pattern (`cacheService -> lazyService -> retryService -> restService`).
