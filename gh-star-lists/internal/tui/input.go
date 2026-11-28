package tui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/maoyeedy/gh-extensions/gh-star-lists/internal/domain"
)

func (m model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch {
	case matches(msg, keys.Quit):
		return m, tea.Quit

	case matches(msg, keys.Back):
		return m.handleBack()

	case matches(msg, keys.Left):
		if m.activePane == paneDetail {
			m.activePane = paneList
		}
		return m, nil

	case matches(msg, keys.Right):
		if m.activePane == paneList && m.focusedList != nil {
			return m.activateRepoPane()
		}
		return m, nil

	case matches(msg, keys.Up):
		return m.handleUp()

	case matches(msg, keys.Down):
		return m.handleDown()

	case matches(msg, keys.PgUp):
		return m.handlePageUp()

	case matches(msg, keys.PgDn):
		return m.handlePageDown()

	case matches(msg, keys.Home):
		return m.handleHome()

	case matches(msg, keys.End):
		return m.handleEnd()

	case matches(msg, keys.Enter):
		return m.handleEnter()

	case matches(msg, keys.Sort):
		return m.cycleSort()

	case matches(msg, keys.Refresh):
		return m.handleRefresh()

	case matches(msg, keys.Help):
		m.modal = newHelpModal()
		return m, nil

	case matches(msg, keys.CopyURL):
		return m.handleCopyURL()

	case matches(msg, keys.Delete):
		return m.handleDelete()

	case matches(msg, keys.Preview):
		switch {
		case m.activePane == paneList && len(m.displayedLists) > 0:
			m.modal = newListDetailModal(m.displayedLists[m.listCursor])
		case m.activePane == paneDetail && len(m.displayedRepos) > 0:
			m.modal = newRepoDetailModal(m.displayedRepos[m.repoCursor], m.openBrowser)
		}
		return m, nil

	case matches(msg, keys.Search):
		return m.activateSearch()

	case matches(msg, keys.Select):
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
		// Refusals the user cannot act on stay plain toasts; only an action
		// the user asked for that failed gets the red "error:" toast.
		cmd := m.setStatus(fmt.Sprintf("No URL for this %s.", target), false)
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
		// A refusal the user cannot act on stays a plain toast.
		cmd := m.setStatus("Cannot remove repos from Unlisted.", false)
		return m, cmd
	}
	if len(m.selected) > 0 {
		m.modal = newBulkRemoveModal(
			m.ctx, m.svc, m.selectedNWOs(), m.lists, m.focusedList.ID, m.focusedList.Name,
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
		mo, cmd := m.activateRepoPane()
		mo.selected = nil
		return mo, cmd
	}
	// paneDetail: open in browser
	return m.openFocusedRepoURL()
}

func (m model) openFocusedRepoURL() (tea.Model, tea.Cmd) {
	if len(m.displayedRepos) == 0 {
		return m, nil
	}
	url := m.displayedRepos[m.repoCursor].URL
	return m, openBrowserCmd(m.openBrowser, url)
}

func openBrowserCmd(openBrowser func(string) error, url string) tea.Cmd {
	return func() tea.Msg {
		if openBrowser != nil && url != "" {
			_ = openBrowser(url)
		}
		return nil
	}
}

func canMutate(list domain.StarList) bool {
	return !list.IsVirtual
}

func (m model) announceListMutationBlocked(list domain.StarList) (model, tea.Cmd) {
	// A refusal the user cannot act on stays a plain toast.
	cmd := m.setStatus(fmt.Sprintf("%s is a virtual list and cannot be deleted.", list.Name), false)
	return m, cmd
}
