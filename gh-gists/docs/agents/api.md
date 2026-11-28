# API and App Guide

Applies when working in `internal/domain`, `internal/githubapi`, or `internal/app` (alongside `../../docs/architecture.md`).

## Code Review Checklist

- [ ] New REST endpoint? Paginate `GET /gists?per_page=100` via `Link` header; honor `ctx.Err()` before each page
- [ ] New service method? Add to `Service` + `lazyService` + `cacheService` + `retryService` + all fakes
- [ ] Cache invalidation? Expose `Invalidate()` and call on `ctrl+r`, post-edit, and post-delete

## Pitfalls & Conventions

- Import `domain` for types (`GistRow`, `GistFile`); import `githubapi` only for `Service` interface and constructors.
- Filter and delete orchestration belong in `internal/app`.
