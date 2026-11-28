package tui

import (
	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/internal/wheel"
)

// handleWheel scrolls the pane under the pointer by the OS wheel step without
// moving focus. Over the list it scrolls the viewport and drags the cursor
// only as far as needed to keep it visible.
func (m model) handleWheel(msg tea.MouseWheelMsg) (tea.Model, tea.Cmd) {
	if m.modal != nil {
		return m, nil
	}
	var dir int
	switch msg.Button {
	case tea.MouseWheelUp:
		dir = -1
	case tea.MouseWheelDown:
		dir = 1
	default:
		return m, nil
	}
	target := m.paneAt(msg.X)
	if target == paneList {
		return m.wheelList(dir * m.wheelStep(m.listBodyHeight()))
	}
	m.scrollPreview(dir * m.wheelStep(m.previewBodyHeight()))
	return m, nil
}

// paneAt maps a pointer column to a pane; in single-pane mode only the focused
// pane is on screen.
func (m model) paneAt(x int) pane {
	g := calcPaneGeometry(m.width)
	if g.singlePane {
		return m.activePane
	}
	if x < g.detailStartX {
		return paneList
	}
	return paneDetail
}

func (m model) wheelStep(bodyHeight int) int {
	if m.opts.WheelLines == wheel.Page {
		return max(1, bodyHeight-1)
	}
	return max(1, m.opts.WheelLines)
}

func (m model) wheelList(delta int) (tea.Model, tea.Cmd) {
	n := len(m.filtered)
	if n == 0 {
		return m, nil
	}
	vis := m.listBodyHeight()
	m.listOffset = max(0, min(m.listOffset+delta, max(0, n-vis)))
	target := max(m.listOffset, min(m.listCursor, m.listOffset+vis-1))
	if target == m.listCursor {
		return m, nil
	}
	return m.setListCursor(target)
}

// listRowsTop is the screen row of the first list row: app header, pane
// title, then the rule or search bar.
const listRowsTop = 3

// handleClick focuses the pane under the pointer; a left click on a list row
// also moves the cursor to it. Clicking the preview ends search typing so
// keys reach the focused pane.
func (m model) handleClick(msg tea.MouseClickMsg) (tea.Model, tea.Cmd) {
	if m.modal != nil || msg.Button != tea.MouseLeft {
		return m, nil
	}
	if m.paneAt(msg.X) == paneDetail {
		m.searchActive = false
		m.activePane = paneDetail
		return m, m.ensureFocusedDetailCmd()
	}
	m.activePane = paneList
	row := msg.Y - listRowsTop
	if row < 0 || row >= m.listBodyHeight() {
		return m, nil
	}
	idx := m.listOffset + row
	if idx >= len(m.filtered) {
		return m, nil
	}
	return m.setListCursor(idx)
}
