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
extension's `domain`, `githubapi`, or `app` package. Change a rule there, not here.
