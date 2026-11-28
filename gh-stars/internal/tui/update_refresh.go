package tui

import (
	"time"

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
	return m, loadListsCmd(m.ctx, m.svc)
}

// toastDuration returns the status-toast lifetime by kind: a failure lingers
// twice as long as a success so its detail can be read. The render-time
// statusExpiry and the clear timer both derive from this one value.
func toastDuration(isErr bool) time.Duration {
	if isErr {
		return 4 * time.Second
	}
	return 2 * time.Second
}
