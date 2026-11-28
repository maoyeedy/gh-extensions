# gh-repos Guidelines

## Extension Invariants

- Follow `../docs/architecture.md` (`internal/domain` owns `RepoRow`, `RootEntry`, `RepoDetail`, and typed errors; `githubapi.Service` is the sole REST API boundary).
- Maintain the decorator chain `cacheService -> lazyService -> RetryService -> restService`; `app.RepoService.Invalidate()` delegates to `svc.(interface{ Invalidate() })`.

## Package Map

| Package | Owns | Does Not Own |
|---|---|---|
| `main` | Entrypoint, TTY/arg guard, dependency wiring | Business logic, UI rendering |
| `domain` | `RepoRow`, `RootEntry`, `RepoDetail`, typed errors | API calls, rendering |
| `app` | Fetch, filter/token parsing, cache coordination, delete orchestration | Rendering, HTTP |
| `githubapi` | REST pagination, lazy detail fetch, cache, retry, delete | UI rendering |
| `tui` | Bubble Tea v2 / Lip Gloss v2 browser, `chroma`, keys, sort, modals | API calls, CLI args |
| `humanize` | Relative ages, file size formatting, star counts | API calls, styling |

## Agent References

- `docs/agents/api.md` -- REST pagination, concurrent detail fetch, `app` orchestration, and extension-local checklist.
- `docs/agents/tui.md` -- visibility tags, sort/filter chips, README/files preview tabs, and deltas from `../docs/tui-conventions.md`.
