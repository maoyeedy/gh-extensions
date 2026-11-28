# Testing & Verification Guide

Applies when writing, pruning, or reviewing tests across any package.

## Test Rules

- Test the wired production implementation, never a test-local copy of it; a copy stays green while the real path rots.
- Expected values are literals from the requirement. Never compute expectations with production helpers (`clampInt`, `repoPaneH`, `applyLimit`) or with the code under test.
- Make fixtures discriminating: sort/filter inputs start out of the expected order, and each sort key ranks the fixture differently, or a no-op implementation passes.
- Assert the exact rendered form when the raw input already contains the fragment; `Contains(out, "2026-06-01")` cannot fail while the input echoes `2026-06-01T00:00:00Z`.
- Don't pin human-only wording or layout you just wrote; assert the decision or counts carried unless a downstream program parses the format or it is a named regression.
- Fakes mirror the production contract, not just the interface: list fakes honor `domain.ListOptions.Limit` like the pager, or caching bugs are invisible.
- Every check must be able to fail: no conditional `t.Skip`, no `t.Logf` standing in for an assertion, no `Contains(x, "")`. If the environment cannot make a check deterministic, delete it.
- Time-dependent code takes an injectable sleep/clock (`RetryService.sleep`, `tui.Options.Now` feeding `model.now`) and an injectable timer (`tui.Options.Tick`); tests never really sleep or depend on wall-clock jitter. Never swap a package global in `TestMain` for a fake timer: it pins every parallel test in the package to one fake; inject the seam through the constructor instead.
- Concurrency in tests: protect recorded call slices with `sync.Mutex` when a fake service is called from `errgroup` goroutines.
- `lipgloss` v2 removed the global profile override (`SetColorProfile` is v1), so tests cannot assert ANSI styling; assert rendered content, not escapes.
- `go test -race` needs cgo, which this toolchain lacks; rely on the `sync.Mutex` rule for fake call recording instead.

## Verification Workflow

- After Go edits: `go tool goimports -w <file>` (or `just fmt`).
- Final gate: `just lint && just check && just hooks-check`.
- Pre-commit hooks (`.githooks/pre-commit`) check conflict markers, large files, EOF newline, ASCII-only text, `goimports`, `go vet`, and `golangci-lint`.
