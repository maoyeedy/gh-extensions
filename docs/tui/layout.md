# Layout, columns and previews

The frame rules live in `reference/design.md` (field, blank row, table header,
rule in `Line` grey, rows, footer; details beside or below; no boxes around
regions). This file records what is particular to each app.

## Lists and columns

- Row 0 is the search field (`ui.NewInput`, the terminal's real cursor) with
  its `/` mark and the total (`99`, or `3 of 99` while a search or filter
  hides some).
- `gh-gists` (`gh-gists/internal/tui/view.go`): columns `Gist`, `Visibility`,
  `Updated`; list gets about 45% from 100 columns. A visibility cell is blank
  unless the gist is `Secret`; details always state visibility in full.
- `gh-repos`: columns `Repository`, `Visibility`, `Stars`, `Pushed`; the
  list gets 60% from 100 columns (`ui.ListFirst`). `Visibility` shows only
  `Private`, `Internal`; `Public` is blank. Star counts are muted text, never
  yellow and never a glyph on each row.
- `gh-stars`: a narrow left list (`List`, `Repositories`) and a wide right list
  (`Repository`, `Language`, `Stars`). Owner text is muted, the name is plain.
  The left count is blank when unknown (`-1`). Below 72 columns the focused
  pane fills the width.
- Columns drop from the least useful first: language, then visibility/stars,
  then the time column. Names truncate at the end, paths at the start.
- Selected rows fill the whole row with `Theme.Selected(active)`. The pane
  without focus gets the grey selection. There is no `>` cursor or focus glyph.
- Marked rows in `gh-gists` and `gh-stars` keep a `[x]` column at `ui.MarkX`
  that appears only while something is marked; names stay at `ui.TextX`, so
  marking moves no name, and the count is not repeated in a title.
- Sorting shows as the arrow in the column title; clicking the title changes
  the sort, `s` still cycles every key. A sort key without its own column shows
  its name as the header of the rightmost (time) column (`Updated`, `Language`,
  `Added`, `Pushed`, `Starred`).

## Headers, filters and details

- Headers are `Muted(None).Bold(true)`; the sorted column is `Strong` with its
  arrow. Header and cells share an edge; `Language` in `gh-stars` is left
  aligned with its values.
- Filters reserve the longest label width; changing one moves nothing. The on
  state uses `Theme.Badge(ui.None)`. Visibility words are sentence case.
- Details put one blank row above the buttons and one below; the buttons stay on
  the same row from item to item. The side layout shows the scroll range on the
  facts line; the narrow layout uses the same proportional mark as the lists.

## Details

- Title `Strong`, buttons for the few things people come for (`Open`,
  `Copy URL`; `gh-gists` adds `Copy content` and `Edit`), one facts line the row cannot fit
  (visibility in full, language/license/size or files/size), a rule, then the
  content. `Open` is the one accent-filled button; it does not share a row with
  the selected row.
- No `(no description)`: an empty description row is reserved and left empty.
- `gh-gists` stacks files in one scroll: a single file renders bare, several
  files get a Strong `<filename>` section rule in `Line` grey, and a `> 1 MB`
  file shows the truncation banner. Syntax colours come from `internal/highlight`
  (default foreground, reset before each newline, memoized).
- Markdown, in a gist or a README, is laid out by `internal/markdown` with the
  theme's colours. Pictures are left out and links show only their text, because
  a terminal shows both as long addresses.
- `gh-repos` shows the root files and, in the same scroll, the README under a
  section rule.
  Directories are `Strong`, file sizes muted and end-aligned. `p` keeps a
  details dialog for URL, forks, issues, branch, topics, homepage and dates.
- The scroll position `N-M/T` sits flush-right on the details facts line and is
  dropped first when narrow.
- `gh-stars` has no separate preview; the two panes are the screen.

## Scrolling and caches

- `gh-gists` memoizes assembled preview lines per `(gist id, width)` and
  invalidates them wherever details mutate (arrival, edit, delete, refresh).
- `gh-repos` caches details per repo and keeps the last good rows on refresh.
- `gh-stars` keeps its async preloader and per-list repo cache; wheel and key
  scrolling only change offsets and cursors.
