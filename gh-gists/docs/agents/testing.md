# Testing & Verification Guide

Applies when writing, pruning, or reviewing tests across any package.

## Test Rules

- Test the wired production implementation, never a test-local copy of it; a copy stays green while the real path rots.
- Expected values are literals from the requirement. Never compute expectations with production helpers or with the code under test.
- Assert the exact rendered form when the raw input already contains the fragment.
- Don't pin human-only wording or layout you just wrote unless a downstream program parses the format or it is a named regression.
- Fakes mirror the production contract, not just the interface.
- Every check must be able to fail: no conditional `t.Skip`, no `t.Logf` standing in for an assertion, no `Contains(x, "")`.
- Time-dependent code takes an injectable sleep/clock; tests never really sleep or depend on wall-clock jitter.
- Concurrency in tests: protect recorded call slices with `sync.Mutex` when a fake service is called from `errgroup` goroutines.
- `lipgloss` v2 removed the global profile override (`SetColorProfile` is v1), so tests cannot assert ANSI styling of UI chrome; assert rendered content, not escapes.
- Syntax highlighting is the exception: `highlightCode` emits ANSI for the terminal, so tests may assert its format contract (16-color SGR only, balanced per-line reset, no escapes when `NoColor`). Never extend that exception to lipgloss styles.
- Keep test files split by theme alongside their source files (avoid monolithic >800-line test files).

## Verification Workflow

- After Go edits: `go tool goimports -w <file>` (or `just fmt`).
- Final gate: `just lint && just check && just hooks-check`.
- Pre-commit hooks (`.githooks/pre-commit`) check conflict markers, large files, EOF newline, ASCII-only text, `goimports`, `go vet`, and `golangci-lint`.
