package tui

import (
	tea "charm.land/bubbletea/v2"
)

func (m model) handleRefresh() (tea.Model, tea.Cmd) {
	if inv, ok := m.svc.(invalidatable); ok {
		inv.Invalidate()
	}
	m.preloader.clear()
	m.listsLoading = true
	m.err = nil
	m.lists = nil
	m.displayedRepos = nil
	m.focusedList = nil
	m.activePane = paneList
	m.listCursor = 0
	m.listOffset = 0
	m.repoCursor = 0
	m.repoOffset = 0
	(&m).pruneHidden(m.now())
	m.listsGen++
	return m, loadListsCmd(m.ctx, m.svc, m.listsGen)
}
