# Mouse

- Every view sets `tea.MouseModeAllMotion`. Drawing and clicking share
  `ui.Frame`: anything clickable is a `Zone` (`repo:<i>`, `gist:<i>`,
  `list:<i>`, `sort:<id>`, `cmd:<id>`, `dialog`, `dialog:yes`,
  `dialog:no`, `dialog:close`, `menu:<id>`). A click looks the position up in
  the frame it was drawn in, so there are no hit rectangles to keep in sync.
- Click selects: a row click moves the cursor and focuses its pane; a title
  click changes the sort key; clicking `dialog:yes`/`dialog:no` answers a
  confirmation; a detail dialog's close zone dismisses it, and any click
  dismisses the help overlay. Double click is Enter: opens the repo/gist in the
  browser, or drills into the Star List in `gh-stars`.
- Wheel scrolls what is under the pointer without moving focus: the list
  viewport under the pointer drags its cursor only as far as needed to keep it
  visible; over the details/preview it scrolls the details. An open dialog
  swallows the wheel. Step is three rows per notch unless the OS reports its own.
- Hover only highlights buttons through the same zones.
- Shift+drag still selects text in the terminal while mouse capture is on.
