# gh-extensions workspace

Cross-repo layer for two private daily-driver `gh` extensions: `gh-gists` and `gh-star-lists`. Work here to change what the two share: TUI convention, keymap, wording, UI/UX. Tests, debugging, features and releases belong to the repo that owns them -- cd into it and its own `CLAUDE.md` and `docs/agents/` apply.

## Product

- Both are scanners for a personal collection too large to browse on github.com or through `gh`: hundreds of stars, hundreds of gists. Fast scanning and deleting one item is the product; everything else is secondary.
- Read and delete only. Creating a list, repo, gist or file is out of scope because github.com and `gh` already do it well; do not add creation flows or forms.
- Two panes, one focused: a list and a detail view. The user never leaves the terminal to inspect, copy or delete.
- The two are deliberately not feature-identical. A key or pane belongs to one repo when that repo's data needs it (files and tabs, virtual lists, sort). Consistency is about a shared grammar around them, never mirrored features.
- Published as `gh` extensions under `maoyeedy`, maintained solo, used privately. Every change lands in real daily use, so consistency is worth more than novelty.

## This workspace

- `TUI-CONVENTIONS.md` -- the objective contract: layout, keymap, wording, status, modals, style, floor. Read it before changing any key, hint, string, layout or style in either repo.
- `gh-gists/` and `gh-star-lists/` -- the two clones, each its own git repo with its own upstream and its own release history. This repo ignores them; never commit them here.
- This repo tracks only this file and the convention. It exists for UI/UX consistency, not for test, debug or feature work.

## Cross-repo change loop

1. Inventory before deciding: read `TUI-CONVENTIONS.md`, both `internal/tui/keys.go` and both `docs/agents/tui.md`; for anything larger than a string, run explore agents over both `internal/tui` trees in parallel.
2. Load the `tui-design` skill before deciding a layout, interaction or accessibility change; the convention governs consistency, the skill governs what good terminal UI is.
3. Decide the rule first and write it into `TUI-CONVENTIONS.md`, naming what stays repo-local. The doc is the contract; code follows it.
4. Implement per repo in parallel, one worker per repo, each given the decided rule plus its own file paths. A worker edits only its own repo.
5. Re-check from here: diff the shared surface (keymap, hint lines, status, floor, style tokens) across the two, confirm the doc describes what actually shipped, then run `just lint && just check` in each repo.
6. Commit per repo with conventional commits and push each to its own upstream; commit the convention change here separately.

Note: `just smoke-live` in either repo only boots the TUI from a real terminal (headless it just prints the manual command), and `gh extension install .` on Windows prints a cosmetic "no executable" warning that does not affect dispatch.

## Boundaries

- A change to one repo's behaviour alone is that repo's work, not this workspace's.
- Do not delete or align a key, pane or field that exists for one repo's data model. Align the grammar around it, and record the exception here or in the convention.
- The convention is descriptive: it records what shipped and why. The vision above is the intent it serves; when the two disagree, fix the convention rather than quietly relaxing the vision.
