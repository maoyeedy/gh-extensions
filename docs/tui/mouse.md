# TUI Mouse Handling

Shared mouse-capture, wheel, click hit-testing, and testing contract for `gh-gists`, `gh-repos`, and `gh-stars` (`internal/wheel`).

## Capture and scope

- `gh-gists` and `gh-repos` set `tea.MouseModeCellMotion` on `tea.View` (SGR 1000+1002+1006, required past column 223) and handle only `tea.MouseWheelMsg` and left `tea.MouseClickMsg`. `gh-stars` captures nothing (`tea.MouseModeNone`).
- No `--mouse` flag. Mouse accelerates navigation; every action stays keyboard-reachable.

## Wheel and click behavior

- Wheel scrolls the pane under the pointer without moving focus, by the OS lines-per-notch from shared `internal/wheel` (Windows `WheelScrollLines`, `-1` = one screen; `3` elsewhere). Over the list, scroll the viewport and drag the cursor only to keep it visible.
- Left click focuses the pane under the pointer; on a list row it also moves the cursor there. Clicking the preview pane ends active search typing. Other buttons and drags are ignored; an open modal swallows mouse input.

## Geometry, performance, and portability

- Hit-testing reads `calcPaneGeometry` and the list's fixed top rows; keep them in lockstep with the renderer.
- Every scroll step must stay cheap in `Update` and `View`: memoize expensive renders (such as `internal/highlight`).
- Native text-selection bypass while mouse capture is active is `Shift`+drag on most terminals (`Option` in iTerm2, `Fn` in Terminal.app; target Windows Terminal on Windows).

## Testing

- Test mouse handling with synthetic `tea.MouseWheelMsg` and `tea.MouseClickMsg` in `Update` tests; no PTY or click-simulation harness. Feel is verified by hand.
