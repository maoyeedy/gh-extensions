# gh-gists Guidelines

## Architecture Invariants

- `internal/domain` is the zero-dependency leaf owning `GistRow`, `GistFile`, and typed errors (`ErrAuth`, `ErrNotFound`, `ErrRateLimited`); nothing in `internal/` may import upward.
- `githubapi.Service` is the sole REST API boundary; `tui` never calls GitHub REST endpoints directly.
- `internal/app` orchestrates fetch, filter, cache invalidation, and delete workflows.
- `internal/tui` owns Lip Gloss v2 rendering and consumes `domain` view-model types (`GistRow`, `GistFile`).
- `githubapi` normalizes HTTP errors into `domain.ErrAuth`, `domain.ErrNotFound`, and `domain.ErrRateLimited`; never use string-based error detection.
- Maintain the decorator chain `cacheService -> lazyService -> RetryService -> restService`; `app.GistService.Invalidate()` delegates to `svc.(interface{ Invalidate() })`.

## Package Map

| Package | Owns | Does Not Own |
|---|---|---|
| `main` | Entrypoint, TTY/arg guard, dependency wiring | Business logic, UI rendering |
| `domain` | `GistRow`, `GistFile`, typed errors | API calls, rendering |
| `app` | Fetch, filter, cache coordination, delete orchestration | Rendering, HTTP |
| `githubapi` | REST pagination, lazy gist fetch, cache, retry, delete | UI rendering |
| `tui` | Bubble Tea v2 / Lip Gloss v2 browser, `chroma`, keys, modals | API calls, CLI args |
| `humanize` | Relative ages, file size formatting | API calls, styling |

## Split-File Discipline

- Check existing split files before adding to a large file; if none covers the theme and the addition exceeds ~100 lines, create `<pkg>_<theme>.go` and keep test files split by theme alongside source files.

## Agent References

- `docs/agents/api.md` -- `internal/domain`, `internal/githubapi`, `internal/app` workflows, pitfalls, and review checklist.
- `docs/agents/tui.md` -- `internal/tui` layout, chroma highlighting, multi-file tabs, modals, and extension-local deltas from `../TUI-CONVENTIONS.md`.
- `docs/agents/testing.md` -- test rules, fake/fixture contracts, and verification workflow.
