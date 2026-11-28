# Shared Extension Architecture

Applies to all `gh-<name>` extensions under this monorepo (`internal/domain`, `internal/githubapi`, `internal/app`, `internal/tui`).

## Layering

- `main`: TTY/argument guard (exit 2 when non-interactive or args passed), `NO_COLOR` detection, browser/clipboard wiring (`internal/clipboard`), and service construction.
- `internal/domain`: zero-dependency leaf owning core entities, view-model rows, and typed errors (`ErrAuth`, `ErrNotFound`, `ErrRateLimited`); nothing in `internal/` may be imported upward.
- `internal/githubapi`: sole GitHub REST/GraphQL API boundary; `app` and `tui` never call GitHub endpoints directly.
- `internal/app`: multi-step use-case orchestration (filtering, cache coordination, bulk deletes/updates where the extension allows them).
- `internal/tui`: Bubble Tea v2 / Lip Gloss v2 presentation consuming `domain` view-model rows.

## Service Decorator Chain & Errors

- Compose cross-cutting concerns as `Service` decorators: `cacheService -> lazyService -> RetryService -> transportService` (`restService` or `graphQLService`).
- Keep `cacheService` outermost so `app` and `tui` can reach `svc.(interface{ Invalidate() })` for `ctrl+r` and post-mutation invalidation.
- Delegate auth exclusively to `gh` via `github.com/cli/go-gh/v2`; never store or forward tokens.
- Normalize HTTP/GraphQL errors into `domain.ErrAuth`, `domain.ErrNotFound`, or `domain.ErrRateLimited` inside `internal/githubapi`; use `errors.Is` / `errors.As` everywhere and never match error strings.

## Concurrency & Split-File Discipline

- Use `golang.org/x/sync/errgroup` with bounded concurrency (`SetLimit(5)`) and per-ID result collection for bulk operations.
- Check `ctx.Err()` before each pagination step and at the top of batch loops.
- Before adding >100 lines to a large file, check existing split files and create `<pkg>_<theme>.go` if none covers the theme; keep tests split alongside source files (<800 lines).
