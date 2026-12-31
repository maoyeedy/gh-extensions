# Shared Extension Architecture

Applies to root `internal/` leaf packages and all `gh-<name>` extensions (`internal/domain`, `internal/githubapi`, `internal/app`, `internal/tui`).

## Layering

- Root `internal/`: zero-domain leaf utilities shared across extensions (`clipboard`, `wheel`, `humanize`, `highlight`, `markdown`, `gherrors`, `ghapi`, `tuikit`); never import `gh-<name>/...` upward.
- `main`: TTY/argument guard (exit 2 when non-interactive or args passed), `NO_COLOR` detection, browser/clipboard wiring (`internal/clipboard`), and service construction.
- `internal/domain`: core entities, view-model rows, and thin re-exports of `internal/gherrors` (`ErrAuth`, `ErrNotFound`, `ErrRateLimited`, `AuthError`, `NotFoundError`, `RateLimitError`); nothing in `internal/` may be imported upward.
- `internal/githubapi`: sole GitHub REST/GraphQL API boundary; `app` and `tui` never call GitHub endpoints directly.
- `internal/app`: multi-step use-case orchestration (filtering, cache coordination, bulk deletes/updates where the extension allows them).
- `internal/tui`: Bubble Tea v2 / Lip Gloss v2 presentation consuming `domain` view-model rows and `internal/tuikit` chrome.

## Service Decorator Chain & Errors

- Compose cross-cutting concerns as `Service` decorators: `cacheService -> lazyService -> RetryService -> transportService` (`restService` or `graphQLService`). A new `Service` method lands in every one of them plus each test fake, so the interface stays the only thing callers see.
- Keep `cacheService` outermost so `app` and `tui` can reach `svc.(interface{ Invalidate() })` for `ctrl+r` and post-mutation invalidation.
- Delegate auth exclusively to `gh` via `github.com/cli/go-gh/v2`; never store or forward tokens.
- Normalize HTTP/GraphQL errors with `ghapi.NormalizeError` inside `internal/githubapi`; match `domain.ErrAuth`, `domain.ErrNotFound`, or `domain.ErrRateLimited` via `errors.Is`/`errors.As` everywhere and never match error strings.

## Concurrency & Split-File Discipline

- Use `golang.org/x/sync/errgroup` with bounded concurrency (`SetLimit(5)`) and per-ID result collection for bulk operations.
- Check `ctx.Err()` before each pagination step and at the top of batch loops.
- Before adding >100 lines to a large file, check existing split files and create `<pkg>_<theme>.go` if none covers the theme; keep tests split alongside source files (<800 lines).
