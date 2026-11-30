---
paths:
  - "**/*_test.go"
---

# Go test rules

- Test wired production code, never test-local copies, getters, constructors, or library features; every check must be able to fail (no conditional `t.Skip`, `t.Logf`-as-assert, or `Contains(x, "")`).
- Use literal expected values from the requirement and discriminating fixtures (out-of-order inputs, distinct sort ranks); assert exact rendered output whenever the raw input already contains the searched fragment.
- Assert the decision or counts rather than human-only wording or layout unless a downstream parser contract or named regression requires it; `lipgloss` v2 has no global profile override, so assert stripped content rather than ANSI escapes (exception: `internal/highlight` 16-color SGR contract).
- Make fakes mirror production contracts, not just interfaces; protect recorded call slices with `sync.Mutex` when called from `errgroup` goroutines, and run `just race` after touching code that goroutines share (it needs `gcc` on PATH; see `scripts/dev-tools.txt`).
- Inject clocks, timers, and `Sleep` seams through constructors rather than sleeping in tests or swapping package globals in `TestMain`.
- Keep test files split by theme alongside source files (under 800 lines).
- When auditing or pruning a test suite, use the `test-prune` skill if installed.
