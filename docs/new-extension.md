# Adding a New Extension

`justfile`, `.gitignore`, and `.github/workflows/ci.yml` auto-discover every `./gh-<name>/main.go` directory. Follow this checklist to add a new `gh-<name>` extension.

## 1. Scaffold extension code

1. Create `gh-<name>/main.go` matching existing entrypoints: reject CLI args (exit 2), require interactive stdin/stdout TTYs (exit 2), honor `NO_COLOR`, wire `go-gh/v2` browser + `internal/clipboard.CopyToClipboard`, and launch `tui.Run`.
2. Structure packages per `docs/architecture.md`: `internal/domain`, `internal/githubapi`, `internal/app`, and `internal/tui` (following `docs/tui-conventions.md`).
3. Write tests per `docs/testing.md` and run `just lint && just check && just hooks-check`.

## 2. Add extension docs

1. Add `gh-<name>/CLAUDE.md` with only extension-specific invariants, package map, and `docs/agents/` pointers.
2. Add `gh-<name>/README.md` matching `.claude/rules/readme-extension.md`.
3. Add `gh-<name>/docs/agents/api.md` and `gh-<name>/docs/agents/tui.md` for extension-local checklists and pitfalls.

## 3. Register in monorepo

1. Add a row for `gh-<name>` to root `README.md` (`## Extensions`).
2. Add `gh-<name>` under `workflow_dispatch.inputs.extension.options` in `.github/workflows/release.yml`.

## 4. Create thin distribution repo & release

1. Create `maoyeedy/gh-<name>` containing only a stub `README.md` (linking to `maoyeedy/gh-extensions`) and `LICENSE`.
2. Set `gh-<name>` homepage to `https://github.com/maoyeedy/gh-extensions`, add topic `gh-extension`, and disable issues/wiki/projects.
3. Add `maoyeedy/gh-<name>` to the `gh-extensions` fine-grained PAT (`Contents: Read and write`).
4. Push tag `gh-<name>/v1.0.0` (or run the Release workflow manually) to publish prebuilt binaries.
