# Modals, dialogs and help

The base dialog rules are in `reference/design.md`: a square outline with no
surface, Cancel as the default, the danger button only for the destructive
action, one accent fill at a time.

## Implementation

- `internal/ui` owns the parts: `ui.Confirm` (confirm dialogs, zones
  `dialog:yes` and `dialog:no`), `f.Panel` (outlined content dialog) and
  `f.Help` (help from the same binding groups the footer reads);
  `internal/tuikit` only adapts the binding tables. `f.Recede` turns the screen
  behind a dialog into grey text and drops its click zones.
- One modal pointer on the model; keys route to it first except quit. Clicking a
  confirm button (`dialog:yes`/`dialog:no`) answers the dialog, a detail
  dialog's `Close` dismisses it, and a click dismisses the help overlay;
  clicking elsewhere inside a confirmation is inert.

## Confirmations and mutation tiers

- `gh-gists`: `ctrl+d` opens `Delete "notes.md"?` with the gist's ID, which tells
  gists with the same file name apart, or `Delete 3 gists?` with how many of
  them the search or filter hides, then "This cannot be undone."
- `gh-stars`: `ctrl+d` on a list opens `Delete list "Unity"?` and says that its
  repositories stay starred; on a repository or a selection it opens
  `Remove ... from "Unity"?` and says what stays, with the hidden count.
  `Unlisted` refuses mutations with a status line.
- `gh-repos` offers no destructive action at all.
- Async submissions lock input and show `Deleting...` or `Removing...`; a failed
  bulk removal stays open, lists the repositories that are still there and
  offers `Try again` and `Close`.

## Detail and help dialogs

- `p` in `gh-repos` and `gh-stars` opens a read-only details dialog
  (`f.Panel`, labels and values on `ui.Facts`) with URL and metadata the panes
  do not carry, with the buttons `Open` (`enter`, keeps the dialog open) and
  `Close` (`p`/`esc`). A list has only `Close`.
- `?` opens the help dialog built from `keys.helpGroups()`; any key closes it.
  Navigation bindings are omitted; everything else is listed with the same key
  names the footer and buttons use.
