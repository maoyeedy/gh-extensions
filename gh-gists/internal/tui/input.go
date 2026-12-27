package tui

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/app"
	"github.com/maoyeedy/gh-extensions/internal/tuikit"
)

func (m model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if tuikit.Matches(msg, keys.Quit) {
		return m, tea.Quit
	}

	if m.modal != nil {
		return m.handleModalKey(msg)
	}

	if m.searchActive {
		return m.handleSearchKey(msg)
	}

	switch {
	case tuikit.Matches(msg, keys.Help):
		m.modal = newHelpModal()
		return m, nil
	case tuikit.Matches(msg, keys.Refresh):
		return m.triggerRefresh()
	case tuikit.Matches(msg, keys.Search):
		m.searchActive = true
		m.activePane = paneList
		return m, nil
	case tuikit.Matches(msg, keys.Filter):
		m.filterMode = m.filterMode.Next()
		m.applyFilter()
		return m, m.ensureFocusedDetailCmd()
	case tuikit.Matches(msg, keys.Back):
		return m.handleEscape()
	case tuikit.Matches(msg, keys.Left):
		m.activePane = paneList
		return m, nil
	case tuikit.Matches(msg, keys.Right):
		m.activePane = paneDetail
		return m, m.ensureFocusedDetailCmd()
	case tuikit.Matches(msg, keys.Up):
		return m.moveVertical(-1)
	case tuikit.Matches(msg, keys.Down):
		return m.moveVertical(1)
	case tuikit.Matches(msg, keys.PgUp):
		return m.movePage(-1)
	case tuikit.Matches(msg, keys.PgDn):
		return m.movePage(1)
	case tuikit.Matches(msg, keys.Home):
		return m.moveEdge(true)
	case tuikit.Matches(msg, keys.End):
		return m.moveEdge(false)
	case tuikit.Matches(msg, keys.Select):
		m.toggleSelect()
		return m, nil
	case tuikit.Matches(msg, keys.CopyURL):
		return m.triggerCopyURL()
	case tuikit.Matches(msg, keys.Open):
		return m.triggerOpenBrowser()
	case tuikit.Matches(msg, keys.Edit):
		return m.triggerEdit()
	case tuikit.Matches(msg, keys.Delete):
		return m.triggerDeletePrompt()
	}
	return m, nil
}

func (m model) handleModalKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch m.modal.kind {
	case modalHelp:
		if tuikit.Matches(msg, keys.Help) || tuikit.Matches(msg, keys.Back) {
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
		if s == "n" || tuikit.Matches(msg, keys.Back) {
			m.modal = nil
			return m, nil
		}
		return m, nil
	}
	return m, nil
}

func (m model) handleSearchKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch {
	case tuikit.Matches(msg, keys.Back):
		m.searchActive = false
		m.searchQuery = ""
		m.applyFilter()
		return m, m.ensureFocusedDetailCmd()
	case msg.String() == "enter":
		m.searchActive = false
		return m, nil
	case msg.Code == tea.KeyUp:
		return m.moveList(-1)
	case msg.Code == tea.KeyDown:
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
		return m.typeSearch(msg.Text)
	}
}

// typeSearch appends typed or pasted text to the live query.
func (m model) typeSearch(text string) (tea.Model, tea.Cmd) {
	if text == "" {
		return m, nil
	}
	m.searchQuery += text
	m.applyFilter()
	return m, m.ensureFocusedDetailCmd()
}

// handlePaste feeds an active search; anywhere else a paste is ignored.
func (m model) handlePaste(msg tea.PasteMsg) (tea.Model, tea.Cmd) {
	if m.modal != nil || !m.searchActive {
		return m, nil
	}
	return m.typeSearch(tuikit.PasteLine(msg.Content))
}

func (m model) handleEscape() (tea.Model, tea.Cmd) {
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

func (m model) moveVertical(delta int) (tea.Model, tea.Cmd) {
	if m.activePane == paneList {
		return m.moveList(delta)
	}
	m.scrollPreview(delta)
	return m, nil
}

func (m model) movePage(dir int) (tea.Model, tea.Cmd) {
	if m.activePane == paneList {
		step := max(1, m.listBodyHeight()-1)
		return m.moveList(dir * step)
	}
	step := max(1, m.previewBodyHeight()-1)
	m.scrollPreview(dir * step)
	return m, nil
}

func (m model) moveEdge(top bool) (tea.Model, tea.Cmd) {
	if m.activePane == paneList {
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
	m.previewOffset = 0
	m.ensureListCursorVisible()
	return m, m.ensureFocusedDetailCmd()
}

func (m *model) scrollPreview(delta int) {
	maxOff := m.maxPreviewOffset()
	m.previewOffset = max(0, min(m.previewOffset+delta, maxOff))
}

func (m model) maxPreviewOffset() int {
	lines := m.previewCodeLines(m.currentPreviewWidth())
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

// hiddenSelectedCount counts selected gists the search or filter does not show.
func (m model) hiddenSelectedCount() int {
	hidden := len(m.selected)
	for _, g := range m.filtered {
		if _, ok := m.selected[g.ID]; ok {
			hidden--
		}
	}
	return hidden
}

func (m model) currentPreviewWidth() int {
	if m.width <= 0 {
		return 80
	}
	return calcPaneGeometry(m.width).detailWidth
}
