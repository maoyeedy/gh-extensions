---
paths:
  - "gh-*/internal/domain/**"
  - "gh-*/internal/githubapi/**"
  - "gh-*/internal/app/**"
  - "internal/**"
---

# API and architecture rules

- Enforce one-way dependencies: `internal/` at repo root holds zero-domain leaves (`clipboard`, `wheel`, `humanize`, `highlight`, `gherrors`, `ghapi`, `tuikit`), each extension's `internal/domain` owns core/view-model types and re-exports `gherrors`, `internal/githubapi` is the sole REST/GraphQL boundary, and `internal/app` orchestrates use cases.
- Compose `githubapi.Service` as `cacheService -> lazyService -> RetryService -> transportService` with `cacheService` outermost so `app` and `tui` can reach `svc.(interface{ Invalidate() })`; add any new `Service` method to `Service`, `lazyService`, `cacheService`, `RetryService`, and all test fakes.
- Delegate auth exclusively to `gh` via `github.com/cli/go-gh/v2` (never store or forward tokens) and normalize transport errors in `internal/githubapi` via `ghapi.NormalizeError` so callers match `domain.ErrAuth`, `domain.ErrNotFound`, and `domain.ErrRateLimited` with `errors.Is`/`errors.As`.
- Check `ctx.Err()` before each pagination step and batch iteration, and bound bulk concurrency with `errgroup.SetLimit(5)` plus per-item result collection.
- Keep files split by theme (`<pkg>_<theme>.go`, under 800 lines) rather than growing monolithic files.
