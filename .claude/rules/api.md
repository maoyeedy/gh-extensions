---
paths:
  - "gh-*/internal/domain/**"
  - "gh-*/internal/githubapi/**"
  - "gh-*/internal/app/**"
  - "internal/**"
---

# API and architecture rules

Layering, the `Service` decorator chain, error normalization, and concurrency
rules live in `docs/architecture.md`. Read it before changing `internal/` or an
extension's `domain`, `githubapi`, or `app` package. Do not restate a rule in
this file: a second hand copy is what drifts, and nothing checks it.

| Touching | Read |
|---|---|
| package layering, service chain, error mapping, `errgroup` bounds, file splits | `docs/architecture.md` |
| that extension's endpoints, cache keys, filter tokens, invariants | `gh-<name>/CLAUDE.md` |
| test-only techniques (fakes, clocks, race runs) | `.claude/rules/tests.md` |
