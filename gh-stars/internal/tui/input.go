package tui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
	"github.com/maoyeedy/gh-extensions/internal/tuikit"
)

func (m model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch {
	case tuikit.Matches(msg, keys.Quit):
		return m, tea.Quit

	case tuikit.Matches(msg, keys.Back):
		return m.handleBack()

	case tuikit.Matches(msg, keys.Left):
		if m.activePane == paneDetail {
			m.activePane = paneList
		}
		return m, nil

	case tuikit.Matches(msg, keys.Right):
		if m.activePane == paneList && m.focusedList != nil {
			return m.activateRepoPane()
		}
		return m, nil

	case tuikit.Matches(msg, keys.Up):
		return m.handleUp()

	case tuikit.Matches(msg, keys.Down):
		return m.handleDown()

	case tuikit.Matches(msg, keys.PgUp):
		return m.handlePageUp()

	case tuikit.Matches(msg, keys.PgDn):
		return m.handlePageDown()

	case tuikit.Matches(msg, keys.Home):
		return m.handleHome()

	case tuikit.Matches(msg, keys.End):
		return m.handleEnd()

	case tuikit.Matches(msg, keys.Enter):
		return m.handleEnter()

	case tuikit.Matches(msg, keys.Sort):
		return m.cycleSort()

	case tuikit.Matches(msg, keys.Refresh):
		return m.handleRefresh()

	case tuikit.Matches(msg, keys.Help):
		m.modal = newHelpModal()
		return m, nil

	case tuikit.Matches(msg, keys.CopyURL):
		return m.handleCopyURL()

	case tuikit.Matches(msg, keys.Delete):
		return m.handleDelete()

	case tuikit.Matches(msg, keys.Preview):
		switch {
		case m.activePane == paneList && len(m.displayedLists) > 0:
			m.modal = newListDetailModal(m.displayedLists[m.listCursor])
		case m.activePane == paneDetail && len(m.displayedRepos) > 0:
			m.modal = newRepoDetailModal(m.displayedRepos[m.repoCursor], m.openBrowser)
		}
		return m, nil

	case tuikit.Matches(msg, keys.Search):
		return m.activateSearch()

	case tuikit.Matches(msg, keys.Select):
		return m.handleSelect()
	}

	return m, nil
}

func (m model) handleCopyURL() (tea.Model, tea.Cmd) {
	var url, target string
	if m.activePane == paneList {
		if len(m.displayedLists) == 0 {
			return m, nil
		}
		url = m.displayedLists[m.listCursor].URL
		target = "list"
	} else {
		if len(m.displayedRepos) == 0 {
			return m, nil
		}
		url = m.displayedRepos[m.repoCursor].URL
		target = "repo"
	}
	if url == "" {
		cmd := m.setStatus(fmt.Sprintf("No URL for this %s.", target), true)
		return m, cmd
	}
	if m.copyClipboard != nil {
		if err := m.copyClipboard(url); err != nil {
			cmd := m.setStatus(fmt.Sprintf("Copy failed: %v", err), true)
			return m, cmd
		}
	}
	cmd := m.setStatus(fmt.Sprintf("Copied %s URL.", target), false)
	return m, cmd
}

func (m model) handleDelete() (tea.Model, tea.Cmd) {
	if m.activePane == paneList {
		if len(m.displayedLists) == 0 {
			return m, nil
		}
		list := m.displayedLists[m.listCursor]
		if !canMutate(list) {
			return m.announceListMutationBlocked(list)
		}
		m.modal = newDeleteListModal(m.ctx, m.svc, list)
		return m, nil
	}
	if len(m.displayedRepos) == 0 || m.focusedList == nil {
		return m, nil
	}
	if !canMutate(*m.focusedList) {
		cmd := m.setStatus("Cannot remove repos from Unlisted.", true)
		return m, cmd
	}
	if len(m.selected) > 0 {
		m.modal = newBulkRemoveModal(
			m.ctx, m.svc, m.selectedNWOs(), m.hiddenSelectedCount(),
			m.focusedList.ID, m.focusedList.Name,
		)
	} else {
		repo := m.displayedRepos[m.repoCursor]
		m.modal = newRemoveRepoModal(m.ctx, m.svc, repo, m.focusedList.ID, m.focusedList.Name)
	}
	return m, nil
}

func (m model) handleEnter() (tea.Model, tea.Cmd) {
	if m.activePane == paneList {
		if len(m.displayedLists) == 0 {
			return m, nil
		}
		// Opening a list drops the selection first, so it cannot pin the old one.
		m.selected = nil
		return m.activateRepoPane()
	}
	// paneDetail: open in browser
	return m.openFocusedRepoURL()
}

func (m model) openFocusedRepoURL() (tea.Model, tea.Cmd) {
	if len(m.displayedRepos) == 0 {
		return m, m.setStatus("No repository selected.", true)
	}
	if m.opening {
		return m, m.setStatus("The browser is already opening.", false)
	}
	url := m.displayedRepos[m.repoCursor].URL
	if url == "" {
		return m, m.setStatus("This repository has no URL.", true)
	}
	if m.openBrowser == nil {
		return m, m.setStatus("browser launcher is not configured", true)
	}
	m.opening = true
	return m, tea.Batch(m.setStatus("Opening in browser...", false), openBrowserCmd(m.openBrowser, url))
}

func openBrowserCmd(openBrowser func(string) error, url string) tea.Cmd {
	return func() tea.Msg {
		if openBrowser == nil || url == "" {
			return browserDoneMsg{}
		}
		return browserDoneMsg{err: openBrowser(url)}
	}
}

func canMutate(list domain.StarList) bool {
	return !list.IsVirtual
}

func (m model) announceListMutationBlocked(list domain.StarList) (model, tea.Cmd) {
	cmd := m.setStatus(list.Name+" is a virtual list and cannot be deleted.", true)
	return m, cmd
}
