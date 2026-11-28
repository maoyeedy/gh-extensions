# Adding a New Extension

`justfile`, `.gitignore`, and `.github/workflows/ci.yml` auto-discover every `./gh-<name>/main.go` directory. Follow this checklist to add a new `gh-<name>` extension.

## 1. Scaffold extension code

1. Create `gh-<name>/` following the shared architecture, TUI, and testing docs (use `gh-gists/main.go` as the entrypoint reference).
2. Run the workspace verification gate.

## 2. Add extension docs

1. Add `gh-<name>/CLAUDE.md`, `gh-<name>/README.md`, and `gh-<name>/docs/agents/{api.md,tui.md}` for extension-local invariants and pitfalls.

## 3. Register in monorepo

1. Add a row for `gh-<name>` to root `README.md` (`## Extensions`).
2. Add `gh-<name>` under `workflow_dispatch.inputs.extension.options` in `.github/workflows/release.yml`.
3. Run `just install gh-<name>` so `gh <name>` resolves locally; the pre-commit hook warns until every `gh-*/main.go` is registered.

## 4. Create thin distribution repo & release

1. Create `maoyeedy/gh-<name>` containing only a stub `README.md` (linking to `maoyeedy/gh-extensions`) and `LICENSE`.
2. Set `gh-<name>` homepage to `https://github.com/maoyeedy/gh-extensions`, add topic `gh-extension`, and disable issues/wiki/projects.
3. Add `maoyeedy/gh-<name>` to the `gh-extensions` fine-grained PAT (`Contents: Read and write`).
4. Push tag `gh-<name>/v1.0.0` (or run the Release workflow manually) to publish prebuilt binaries.
