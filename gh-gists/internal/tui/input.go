package tui

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/app"
)

func (m model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if matches(msg, keys.Quit) {
		return m, tea.Quit
	}

	if m.modal != nil {
		return m.handleModalKey(msg)
	}

	if m.searchActive {
		return m.handleSearchKey(msg)
	}

	switch {
	case matches(msg, keys.Help):
		m.modal = newHelpModal()
		return m, nil
	case matches(msg, keys.Refresh):
		return m.triggerRefresh()
	case matches(msg, keys.Search):
		m.searchActive = true
		m.activePane = paneList
		m.fullscreen = false
		return m, nil
	case matches(msg, keys.Filter):
		m.filterMode = m.filterMode.Next()
		m.applyFilter()
		return m, m.ensureFocusedDetailCmd()
	case matches(msg, keys.Back):
		return m.handleEscape()
	case matches(msg, keys.Left):
		m.fullscreen = false
		m.activePane = paneList
		return m, nil
	case matches(msg, keys.Right):
		m.activePane = paneDetail
		return m, m.ensureFocusedDetailCmd()
	case matches(msg, keys.Enter):
		return m.handleEnter()
	case matches(msg, keys.NextFile):
		return m.cycleFileTab(1), nil
	case matches(msg, keys.PrevFile):
		return m.cycleFileTab(-1), nil
	case matches(msg, keys.Up):
		return m.moveVertical(-1)
	case matches(msg, keys.Down):
		return m.moveVertical(1)
	case matches(msg, keys.PgUp):
		return m.movePage(-1)
	case matches(msg, keys.PgDn):
		return m.movePage(1)
	case matches(msg, keys.Home):
		return m.moveEdge(true)
	case matches(msg, keys.End):
		return m.moveEdge(false)
	case matches(msg, keys.Select):
		m.toggleSelect()
		return m, nil
	case matches(msg, keys.CopyURL):
		return m.triggerCopyURL()
	case matches(msg, keys.Open):
		return m.triggerOpenBrowser()
	case matches(msg, keys.Edit):
		return m.triggerEdit()
	case matches(msg, keys.Delete):
		return m.triggerDeletePrompt()
	}
	return m, nil
}

func (m model) handleModalKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch m.modal.kind {
	case modalHelp:
		if matches(msg, keys.Help) || matches(msg, keys.Back) {
			m.modal = nil
		}
		return m, nil
	case modalConfirmDelete:
		s := strings.ToLower(msg.String())
		if s == "y" {
			ids := m.modal.deleteIDs
			bulk := m.modal.bulk
			m.modal = nil
			return m.executeDelete(ids, bulk)
		}
		if s == "n" || matches(msg, keys.Back) {
			m.modal = nil
			return m, nil
		}
		return m, nil
	}
	return m, nil
}

func (m model) handleSearchKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch {
	case matches(msg, keys.Back):
		m.searchActive = false
		m.searchQuery = ""
		m.applyFilter()
		return m, m.ensureFocusedDetailCmd()
	case matches(msg, keys.Enter):
		m.searchActive = false
		return m, nil
	case matches(msg, keys.Up):
		return m.moveList(-1)
	case matches(msg, keys.Down):
		return m.moveList(1)
	case msg.String() == "backspace":
		if len(m.searchQuery) > 0 {
			runes := []rune(m.searchQuery)
			m.searchQuery = string(runes[:len(runes)-1])
			m.applyFilter()
			return m, m.ensureFocusedDetailCmd()
		}
		return m, nil
	default:
		if msg.Text != "" {
			m.searchQuery += msg.Text
			m.applyFilter()
			return m, m.ensureFocusedDetailCmd()
		}
	}
	return m, nil
}

func (m model) handleEscape() (tea.Model, tea.Cmd) {
	if m.fullscreen {
		m.fullscreen = false
		return m, nil
	}
	if m.activePane == paneDetail {
		m.activePane = paneList
		return m, nil
	}
	if m.searchQuery != "" {
		m.searchQuery = ""
		m.applyFilter()
		return m, m.ensureFocusedDetailCmd()
	}
	if m.filterMode != app.FilterAll {
		m.filterMode = app.FilterAll
		m.applyFilter()
		return m, m.ensureFocusedDetailCmd()
	}
	if len(m.selected) > 0 {
		clear(m.selected)
		return m, nil
	}
	return m, nil
}

func (m model) handleEnter() (tea.Model, tea.Cmd) {
	if _, ok := m.focusedGist(); !ok {
		return m, nil
	}
	m.activePane = paneDetail
	if m.width >= singlePaneThreshold {
		m.fullscreen = !m.fullscreen
	}
	return m, m.ensureFocusedDetailCmd()
}

func (m model) moveVertical(delta int) (tea.Model, tea.Cmd) {
	if m.activePane == paneList && !m.fullscreen {
		return m.moveList(delta)
	}
	m.scrollPreview(delta)
	return m, nil
}

func (m model) movePage(dir int) (tea.Model, tea.Cmd) {
	if m.activePane == paneList && !m.fullscreen {
		step := max(1, m.listBodyHeight()-1)
		return m.moveList(dir * step)
	}
	step := max(1, m.previewBodyHeight()-1)
	m.scrollPreview(dir * step)
	return m, nil
}

func (m model) moveEdge(top bool) (tea.Model, tea.Cmd) {
	if m.activePane == paneList && !m.fullscreen {
		if len(m.filtered) == 0 {
			return m, nil
		}
		target := 0
		if !top {
			target = len(m.filtered) - 1
		}
		return m.setListCursor(target)
	}
	if top {
		m.previewOffset = 0
	} else {
		m.previewOffset = m.maxPreviewOffset()
	}
	return m, nil
}

func (m model) moveList(delta int) (tea.Model, tea.Cmd) {
	if len(m.filtered) == 0 {
		return m, nil
	}
	return m.setListCursor(m.listCursor + delta)
}

func (m model) setListCursor(target int) (tea.Model, tea.Cmd) {
	if len(m.filtered) == 0 {
		return m, nil
	}
	target = max(0, min(target, len(m.filtered)-1))
	if target == m.listCursor {
		return m, nil
	}
	m.listCursor = target
	m.activeFileIdx = 0
	m.previewOffset = 0
	m.ensureListCursorVisible()
	return m, m.ensureFocusedDetailCmd()
}

func (m model) cycleFileTab(delta int) model {
	g, ok := m.focusedGist()
	if !ok || len(g.Files) <= 1 {
		return m
	}
	n := len(g.Files)
	m.activeFileIdx = (m.activeFileIdx + delta + n) % n
	m.previewOffset = 0
	return m
}

func (m *model) scrollPreview(delta int) {
	maxOff := m.maxPreviewOffset()
	m.previewOffset = max(0, min(m.previewOffset+delta, maxOff))
}

func (m model) maxPreviewOffset() int {
	lines := m.previewCodeLines()
	vis := m.previewBodyHeight()
	if len(lines) <= vis {
		return 0
	}
	return len(lines) - vis
}

func (m *model) toggleSelect() {
	g, ok := m.focusedGist()
	if !ok {
		return
	}
	if _, exists := m.selected[g.ID]; exists {
		delete(m.selected, g.ID)
	} else {
		m.selected[g.ID] = struct{}{}
	}
}

func (m model) selectedIDsInOrder() []string {
	var ids []string
	for _, g := range m.gists {
		if _, ok := m.selected[g.ID]; ok {
			ids = append(ids, g.ID)
		}
	}
	if len(ids) == len(m.selected) {
		return ids
	}
	for id := range m.selected {
		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	return ids
}
