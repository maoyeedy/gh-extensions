# Modals, dialogs and help

The base dialog rules are in `reference/design.md`: a square outline with no
surface, Cancel as the default, the danger button only for the destructive
action, one accent fill at a time.

## Implementation

- `internal/tuikit` owns the parts: `Panel` (confirm dialogs), `Open` (outlined
  content dialog) and `DrawHelp` (help from the same binding groups the footer
  reads). `ui.Frame.Recede` turns the screen behind a dialog into grey text and
  drops its click zones.
- One modal pointer on the model; keys route to it first except quit. Clicking a
  dialog button or the close zone answers it; the background is inert.

## Confirmations and mutation tiers

- `gh-gists`: `ctrl+d` opens `Delete gist?` for the focused gist or
  `Delete N selected gists?` for the selection, naming the subject, the ID where
  it fits, how many marked gists the search/filter hides, and "This cannot be
  undone." Buttons `Delete` (danger) and `Cancel`; `y` confirms, `n`/`esc` and
  default `enter`/button click cancel. `tab`/arrows move focus to Delete.
- `gh-stars`: `ctrl+d` on a list opens `Delete List` naming the list, its repo
  count and irreversibility; on a repo pane it opens `Remove from List` (or the
  bulk confirmation with the hidden count), naming what stays starred and in
  other lists. `Unlisted` refuses mutations with a status line.
- `gh-repos` offers no destructive action at all.
- Async submissions lock input and show `submitting...`; a failed bulk removal
  stays open in a `Remove failed` dialog with `enter/r retry` and `esc close`
  and lists the failed repositories.

## Detail and help dialogs

- `p` in `gh-repos` and `gh-stars` opens a read-only details dialog
  (`tuikit.Open`) with URL and metadata the panes do not carry; `p`/`esc` or
  the close zone closes it. Repo details in `gh-stars` also open the browser on
  `enter` and keep the dialog open.
- `?` opens the help dialog built from `keys.helpGroups()`; `?`/`esc` closes it.
  Navigation bindings are omitted; everything else is listed with the same key
  names the footer and buttons use.
