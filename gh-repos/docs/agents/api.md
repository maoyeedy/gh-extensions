# API and App Guide

Applies when working in `internal/domain`, `internal/githubapi`, or `internal/app`.

## Code Review Checklist

- [ ] New REST endpoint? Paginate `GET /user/repos?affiliation=owner&sort=pushed&direction=desc&per_page=100` via `Link` header; honor `ctx.Err()` before each page
- [ ] New detail fetch? Treat HTTP 404 on `/readme` and `/contents` as empty state, not fatal error
- [ ] New service method? Add to `Service` + `lazyService` + `cacheService` + `RetryService` + all fakes
- [ ] Cache invalidation? Expose `Invalidate()` and call on `ctrl+r` and post-delete

## Pitfalls & Conventions

- Import `domain` for types (`RepoRow`, `RootEntry`, `RepoDetail`); import `githubapi` only for `Service` interface and constructors.
- Filter token parsing (`is:*`, `lang:*`) and bulk delete orchestration belong in `internal/app`.
