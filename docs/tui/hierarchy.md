# TUI Mode Hierarchy and Statecharts

Shared pane/focus/search/modal hierarchy for `gh-gists`, `gh-repos`, and `gh-stars`, written as statecharts instead of left to manual testing. `docs/tui/layout.md` owns how the frame looks, `docs/tui/interaction.md` owns how keys behave, and this doc owns which modes exist, how they stack, and how they hand off; `just tuimap` fails when the statecharts drift from the code they describe.

## Hierarchy: who wins

Input precedence, first match handles the key (verified per `Update` in all three extensions):

1. quit (`ctrl+q`/`ctrl+c`) -- quits from every mode, checked before modal routing.
2. modal -- one modal pointer, no stack; an open modal swallows every other key and mouse event.
3. search -- an active search bar swallows printable input in its pane; only navigation passes through (`up`/`down` in `gh-gists`/`gh-repos`, plus `pgup`/`pgdown`/`home`/`end` in `gh-stars`).
4. pane keys -- bindings dispatched to the focused pane; bindings without a pane guard act from both panes on the focused item.

Display precedence, later layers cover earlier ones: frame (header/body/footer) -> panes (two at `>= 72` cols, focused pane alone below) -> search bar (replaces the pane's rule row in place) -> modal box (opaque, clears cells behind it) -> floor notice (below `40x20`, checked before everything).

Mode inventory per extension: two pane states (the pane constants), zero or one active search state per searchable pane, and the modal states (the `modalKind` constants). Focus never changes while a modal is open; `esc` unwinds one layer in the order `docs/tui/interaction.md` defines.

## Statechart conventions (the grammar `just tuimap` enforces)

- Each extension has a `## gh-<name>` section below holding exactly one legend table and one mermaid `stateDiagram-v2` block; the section's code is `<name>/internal/tui`. A `gh-<name>` keymap without its section fails the check.
- The diagram uses a strict ASCII subset of `stateDiagram-v2` so GitHub always renders it: `direction LR`, the document-level start `[*] --> app`, `state <id> {` ... `}`, the internal start `[*] --> <state>`, `<src> --> <dst> : <label>`, `<state> --> [*] : <label>`, and `%%` comment lines. Anything else fails the check.
- Leaf state ids are Go identifiers: pane constants (`paneList`, `paneDetail`), `modalKind` constants except the zero value (`modalHelp`, ...), or the model's `*SearchActive` fields minus the `Active` suffix (`searchActive` -> `search`, `listSearchActive` -> `listSearch`). One optional composite (conventionally `app`) groups a diagram's states and carries the document-level start plus the global quit edge `app --> [*]`; it is exempt from the legend.
- Transition labels start with the binding's `helpKey` from `keys.go` (the second `tuikit.NewBinding` argument, for example `up/k`, `enter/o`, `ctrl+d`). Edges leaving a `modal*` state may instead start with `y`, `n`, `n/esc`, or `enter` (modal answers and detail-modal actions), and edges leaving a search state with `enter` (the search editor commits on raw enter): those keys are handled by their own handlers, not keymap bindings, and their grammar lives in `docs/tui/modals.md` and `docs/tui/interaction.md`. Any other first token fails the check.
- The diagram is the mode map, not the key list: draw an edge only where a key changes mode, and never draw a pane's ordinary keys as self-loops. A self-loop is reserved for a state that changes what a key means (a detail modal's `enter` opens the browser, `ctrl+d` on a confirmation runs the mutation). An edge naming a key that no longer exists still fails.
- Modal exit edges are drawn to every pane state the modal can return to, because a modal returns to the pane that opened it; a modal opened from both panes gets both targets.
- Legend columns are `State | Go anchor | Meaning`: every anchor identifier must exist in that extension's `internal/tui`, every `new*Modal` constructor must anchor a modal state, and the legend's states must match the diagram's states exactly.
- Per-key documentation lives in each extension's `## Keybindings` table in `gh-<name>/README.md`, and the check pins it to `keys.go` in both directions: every binding hint needs a row, and every key in a row must be a key or hint the code has. The README is what a user reads; the diagram is what the code must stack.

## gh-gists

Left pane: gist list. Right pane: file preview of the focused gist. One search bar (list pane).

| State | Go anchor | Meaning |
|---|---|---|
| paneList | paneList | focus in the gist list; cursor, selection, and the focused gist |
| paneDetail | paneDetail | focus in the preview; scrolling the file stack |
| search | searchActive | typing in the list search bar; focus is forced to the list |
| modalHelp | modalHelp, newHelpModal | `?` keybindings overlay |
| modalConfirmDelete | modalConfirmDelete, newDeleteConfirmModal | `ctrl+d` delete confirmation, single or bulk selection |

```mermaid
stateDiagram-v2
direction LR
[*] --> app
state app {
    [*] --> paneList
    paneList --> paneDetail : right focus preview
    paneDetail --> paneList : left focus list
    paneDetail --> paneList : esc back
    paneList --> search : / search gists
    paneDetail --> search : / search gists
    search --> paneList : esc clear
    search --> paneList : enter done
    paneList --> modalHelp : ? toggle help
    paneDetail --> modalHelp : ? toggle help
    modalHelp --> paneList : ? or esc close
    modalHelp --> paneDetail : ? or esc close
    paneList --> modalConfirmDelete : ctrl+d delete focused or selected
    paneDetail --> modalConfirmDelete : ctrl+d delete focused or selected
    modalConfirmDelete --> paneList : y confirm delete
    modalConfirmDelete --> paneDetail : y confirm delete
    modalConfirmDelete --> paneList : n/esc cancel
    modalConfirmDelete --> paneDetail : n/esc cancel
}
app --> [*] : ctrl+q quit
```

## gh-repos

Left pane: repo list. Right pane: root file tree, README, and metadata of the focused repo. One search bar (list pane). Strictly read-only: the help overlay and the `p` repo-details modal are its only modals.

| State | Go anchor | Meaning |
|---|---|---|
| paneList | paneList | focus in the repo list; cursor and the focused repo |
| paneDetail | paneDetail | focus in the preview; scrolling the tree and README |
| search | searchActive | typing in the list search bar; focus is forced to the list |
| modalHelp | newHelpModal | `?` keybindings overlay (no `modalKind` zero sentinel: help is the zero kind) |
| modalRepoDetail | modalRepoDetail, newRepoDetailModal | `p` repo details: metadata the panes do not carry (URL, forks, issues, branch, topics, homepage, dates) |

```mermaid
stateDiagram-v2
direction LR
[*] --> app
state app {
    [*] --> paneList
    paneList --> paneDetail : right focus preview
    paneDetail --> paneList : left focus list
    paneDetail --> paneList : esc back
    paneList --> search : / search repos
    paneDetail --> search : / search repos
    search --> paneList : esc clear
    search --> paneList : enter done
    paneList --> modalHelp : ? toggle help
    paneDetail --> modalHelp : ? toggle help
    modalHelp --> paneList : ? or esc close
    modalHelp --> paneDetail : ? or esc close
    paneList --> modalRepoDetail : p repo details
    paneDetail --> modalRepoDetail : p repo details
    modalRepoDetail --> paneList : p or esc close
    modalRepoDetail --> paneDetail : p or esc close
}
app --> [*] : ctrl+q quit
```

## gh-stars

Left pane: Star Lists (including the virtual read-only `Unlisted`). Right pane: repos of the focused list. Each pane has its own search bar. Selection lives in the repo pane and freezes list-pane navigation while it exists.

| State | Go anchor | Meaning |
|---|---|---|
| paneList | paneList | focus in the lists pane; cursor and focused list |
| paneDetail | paneDetail | focus in the repos pane of the focused list |
| listSearch | listSearchActive | typing in the lists search bar |
| repoSearch | repoSearchActive | typing in the repos search bar |
| modalHelp | modalHelp, newHelpModal | `?` overlay; scrolls `j`/`k`, `pgup`/`pgdn` |
| modalConfirmDelete | modalConfirmDelete, newDeleteListModal, newRemoveRepoModal, newBulkRemoveModal | delete list, remove repo, or bulk-remove confirmations; `y` runs async and locks input until the mutation completes |
| modalRepoDetail | modalRepoDetail, newRepoDetailModal | `p` repo details; `enter` opens the repo in the browser and keeps the modal open |
| modalListDetail | modalListDetail, newListDetailModal | `p` list details |

```mermaid
stateDiagram-v2
direction LR
[*] --> app
state app {
    [*] --> paneList
    paneList --> paneDetail : right focus repos
    paneList --> paneDetail : enter open list
    paneDetail --> paneList : left focus lists
    paneDetail --> paneList : esc back
    paneList --> listSearch : / search lists
    paneDetail --> repoSearch : / search repos
    listSearch --> paneList : esc clear
    listSearch --> paneList : enter done
    repoSearch --> paneDetail : esc clear
    repoSearch --> paneDetail : enter done
    paneList --> modalHelp : ? toggle help
    paneDetail --> modalHelp : ? toggle help
    modalHelp --> paneList : ? or esc close
    modalHelp --> paneDetail : ? or esc close
    paneList --> modalListDetail : p list details
    paneDetail --> modalRepoDetail : p repo details
    modalListDetail --> paneList : p or esc close
    modalRepoDetail --> paneDetail : p or esc close
    modalRepoDetail --> modalRepoDetail : enter open in browser
    paneList --> modalConfirmDelete : ctrl+d delete list (virtual lists refuse)
    paneDetail --> modalConfirmDelete : ctrl+d remove focused or selected
    modalConfirmDelete --> paneList : y confirm (async, locks input)
    modalConfirmDelete --> paneDetail : y confirm (async, locks input)
    modalConfirmDelete --> paneList : n/esc cancel
    modalConfirmDelete --> paneDetail : n/esc cancel
    paneList --> paneDetail : esc focus selection owner
}
app --> [*] : ctrl+q quit
```

## Change checklist

- New binding: wire `keys.go`, `input.go` dispatch, `helpGroups()`, and footer per `docs/tui/interaction.md`, then add one row to that extension's README key table; `just tuimap` fails until the table and `keys.go` agree. Draw an edge here only if the key changes mode.
- New pane, modal kind, or search flag: add the state id, a legend row with its Go anchor, and the edges in and out; the check fails while the code has a mode the diagram lacks (or the reverse).
- New modal flow: a `new*Modal` constructor without a legend anchor fails the check; confirm modals keep `docs/tui/modals.md` rules (`y` confirm, `n`/`esc` cancel, async submission locks input).
- New extension: add its `## gh-<name>` section here and its README key table; a keymap without a section fails the check.
- `just tuimap` runs the checker (also part of `just check` and `.githooks/pre-commit` when the hierarchy doc, an extension README, or the tui keymap/modal sources change).
