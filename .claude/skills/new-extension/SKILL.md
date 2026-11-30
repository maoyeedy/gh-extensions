---
name: new-extension
description: Scaffold and register a new gh-<name> extension in this monorepo. Manual, rarely run.
disable-model-invocation: true
argument-hint: <name>
---

# Adding a New Extension

`justfile`, `.gitignore`, and `.github/workflows/ci.yml` auto-discover every `./gh-<name>/main.go` directory. Follow this flat checklist to add a new `gh-<name>` extension; `<name>` comes from the skill argument.

0. Before scaffolding, check every step below against the current repo (the newest `gh-*`, `justfile`, `.github/workflows/release.yml`, `.githooks/commit-msg`, `scripts/snap.sh`, `scripts/readme-shots.sh`). Fix this skill first where it drifted, then follow it.
1. Pick `<name>` so `gh <name>` does not collide with a built-in `gh` command (for example `gh repos` vs `gh repo`).
2. Scaffold `gh-<name>/` (`main.go` plus `internal/{domain,githubapi,app,tui}`) following `docs/architecture.md`, `docs/tui/README.md`, and `.claude/rules/tests.md`, reusing root `internal/{clipboard,wheel,humanize,highlight,gherrors,ghapi,tuikit}` and using `gh-gists/` or `gh-repos/` as the two-pane reference. Keep every tracked file strictly ASCII (use Go `\uXXXX` escapes for UI glyphs) with one trailing newline.
3. Add extension docs: `gh-<name>/CLAUDE.md` (extension-specific invariants and caveats only), `gh-<name>/README.md` (following `.claude/rules/readme.md`), and a `## gh-<name>` section in `docs/tui/hierarchy.md` with its legend table and statechart (`just tuimap` fails until the section exists and the README key table matches the new `keys.go`). Generate the README image with `just readme-shots gh-<name>`, adding a ready marker in `scripts/snap.sh` and, if the extension shows private data, a public-filter key in `scripts/readme-shots.sh`.
4. Register in the monorepo: add a row for `gh-<name>` in root `README.md` (`## Extensions`), add `gh-<name>` under `workflow_dispatch.inputs.extension.options` in `.github/workflows/release.yml`, and add `<name>` to `known` scopes in `.githooks/commit-msg` if new (use the short `<name>` scope in commits, not `gh-<name>`).
5. Verify and manual-test locally: run `just gate`, then `just install gh-<name>` to build and register `gh <name>` locally with `gh`.
6. When ready to publish: create `maoyeedy/gh-<name>` with only a stub `README.md` (linking to `maoyeedy/gh-extensions`) and `LICENSE`, set its homepage to `https://github.com/maoyeedy/gh-extensions`, add topic `gh-extension`, disable issues/wiki/projects, grant `RELEASE_TOKEN` (`Contents: Read and write`), and push tag `gh-<name>/v1.0.0` (or run the Release workflow manually).
