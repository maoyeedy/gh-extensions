# Keys, search, sort and selection

## Dispatch

- Match `tea.KeyPressMsg`; `ctrl+q`/`ctrl+c` always quit; `esc` unwinds one
  layer (dialog/modal, then focus or clear search, then clear filter, then clear
  selection/back to list).
- Pane keys act on the focused pane. The field has focus only while `/` search
  is active: arrows lose their navigation role, `j`/`k` type, `enter` commits
  and `esc` clears; `tab` leaves the field when needed.
- One binding table per app (`keys.go`) feeds keys, footer hints, buttons and
  the help dialog. Never bind bare `q` (text entry), `g`/`G`, `h`/`l` as
  navigation, `ctrl+b`, `ctrl+f`, `ctrl+a`, `ctrl+\` or `ctrl+i`/`ctrl+h`/
  `ctrl+m`/`ctrl+[` separately from Tab/Backspace/Enter/Esc.

## App specifics

- `gh-gists`: `f` cycles `all` -> `public` -> `secret` (index 1 stays
  `public` for old scripts); `e` edits through `gh gist edit`; `space` marks
  for bulk delete; `ctrl+d` opens the confirm. Search is a case-insensitive
  substring across ID, description, filenames and languages.
- `gh-repos`: `f` cycles `all` -> `public` -> `private` -> `fork` ->
  `archived`; `s` cycles `pushed` -> `updated` -> `stars` -> `name` ->
  `language`; `p` opens details; `o` aliases `enter`. Search supports `is:*`,
  `lang:`/`language:` tokens and substrings.
- `gh-stars`: one field at row 0 whose placeholder and query follow the focused
  pane (`Search lists` or `Search repositories`); list search is fuzzy, repo
  search is tokenized fuzzy. `s` cycles list sort `GitHub` -> `name` -> `repos`
  -> `added` and repo sort `GitHub` -> `name` -> `stars` -> `pushed` ->
  `language` -> `starred`. `space` marks repos only in the repo pane; a
  selection belongs to the list it was made in, and list navigation stays
  frozen while it exists. `Unlisted` is read-only.
- Live-data cursor stability: keep the focused item by stable ID (gist ID, repo
  full name, list ID) across refresh/filter/sort, falling back to the nearest
  survivor rather than row 0.

## Search input details

- The text field is a Bubbles `textinput`: typing, `backspace`, `left`/`right`
  and paste all go through it, so the cursor position and repeated characters
  are never stale.
- A new query selects the first match; clearing the query (or leaving search
  with `esc`) keeps the row that was selected under it. `esc` in the field
  clears and returns to the list; `enter` commits.
- `ctrl+y`/`o` against a row with no URL, or `e` on a gist with no files, says
  why in the status line instead of doing nothing. Opening a browser shows
  `Opening in browser...` and refuses a second start until it returns.

## Esc unwind

- Order: close dialog -> focus back to the pane that owns the selection or
  search -> clear active search query (and exit typing) -> clear filter ->
  clear selection -> back to list -> no-op. Never retarget a selection from a
  pane that does not own it.

## Clipboard and external handoff

- `ctrl+y` copies the focused URL and, in `gh-gists`, `c` the content of a file,
  both with `tuikit.Copy`, a `tea.Cmd`. The content is the source as GitHub has
  it, never the preview's lines. Several files open a menu, and a file over 1 MB
  is refused because GitHub sends only its start. `atotto/clipboard` writes
  Unicode; `clip.exe` reads its input in the system code page.
- Interactive external commands (`gh-gists` `e` -> `gh gist edit`) use
  `tea.ExecProcess(exec.Command(...), callback)` with nil stdio so GUI editors
  do not hang; the callback reloads and invalidates caches. Single-file gists
  pass `--filename=<file>`; multi-file gists let `gh` prompt.
