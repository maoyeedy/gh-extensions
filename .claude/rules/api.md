---
paths:
  - "gh-*/internal/domain/**"
  - "gh-*/internal/githubapi/**"
  - "gh-*/internal/app/**"
---

# API and architecture rules

- Follow `docs/architecture.md` and this extension's `docs/agents/api.md` for package layering, service decorators, typed domain errors, and bounded `errgroup` concurrency.
