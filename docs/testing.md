# Testing & Verification Guide

Applies when writing, pruning, or reviewing tests across any package.

## Test Rules

- Test the wired production implementation, never a test-local copy of it; a copy stays green while the real path rots.
- Expected values are literals from the requirement. Never compute expectations with production helpers or with the code under test.
- Make fixtures discriminating: sort/filter inputs start out of the expected order, and each sort key ranks the fixture differently, or a no-op implementation passes.
- Assert the exact rendered form when the raw input already contains the fragment; `Contains(out, "2026-06-01")` cannot fail while the input echoes `2026-06-01T00:00:00Z`.
- Don't pin human-only wording or layout you just wrote; assert the decision or counts carried unless a downstream program parses the format or it is a named regression.
- Fakes mirror the production contract, not just the interface.
- Every check must be able to fail: no conditional `t.Skip`, no `t.Logf` standing in for an assertion, no `Contains(x, "")`. If the environment cannot make a check deterministic, delete it.
- Time-dependent code takes an injectable sleep/clock and injectable timer; tests never really sleep or depend on wall-clock jitter. Never swap a package global in `TestMain` for a fake timer: it pins every parallel test in the package to one fake; inject the seam through the constructor instead.
- Concurrency in tests: protect recorded call slices with `sync.Mutex` when a fake service is called from `errgroup` goroutines.
- `go test -race` needs cgo, which this toolchain lacks; rely on the `sync.Mutex` rule for fake call recording instead.
- `lipgloss` v2 removed the global profile override (`SetColorProfile` is v1), so tests cannot assert ANSI styling of UI chrome; assert rendered content, not escapes.
- Keep test files split by theme alongside their source files (avoid monolithic >800-line test files).

## Extension Notes

- `gh-gists`: `highlightCode` emits ANSI for the terminal, so tests may assert its format contract (16-color SGR only, balanced per-line reset, no escapes when `NoColor`). Never extend that exception to lipgloss styles.
- `gh-stars`: list fakes must honor `domain.ListOptions.Limit` like the pager so caching bugs stay visible; never compute expectations with `clampInt`, `repoPaneH`, or `applyLimit`; injectable seams include `RetryService.sleep`, `tui.Options.Now` feeding `model.now`, and `tui.Options.Tick`.
