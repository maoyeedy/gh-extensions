# gh-gists Guidelines

## Extension Invariants

- Follow `../docs/architecture.md` (`internal/domain` owns `GistRow`, `GistFile`, and typed errors; `githubapi.Service` is the sole REST API boundary).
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

## Agent References

- `docs/agents/api.md` -- REST pagination, `app` orchestration, and extension-local checklist.
- `docs/agents/tui.md` -- chroma 16-color highlighting, stacked multi-file preview, `gh gist edit` handling, and deltas from `../docs/tui-conventions.md`.
