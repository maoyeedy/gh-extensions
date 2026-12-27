package tui

import (
	"slices"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
	"github.com/maoyeedy/gh-extensions/gh-stars/internal/search"
	"github.com/maoyeedy/gh-extensions/internal/tuikit"
)

func (m model) handleSearchKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	activeList := m.activePane == paneList
	switch {
	case tuikit.Matches(msg, keys.Back):
		if activeList {
			m.listSearchActive = false
			return m.setListQuery("")
		} else {
			m.repoSearchActive = false
			m.repoSearchQuery = ""
			m.repoCursor = 0
			m.repoOffset = 0
		}
		m = m.rebuildDisplayed()
		return m, nil
	case tuikit.Matches(msg, keys.Enter):
		if activeList {
			m.listSearchActive = false
		} else {
			m.repoSearchActive = false
		}
		return m, nil
	case msg.Code == tea.KeyBackspace || msg.Code == tea.KeyDelete:
		if activeList {
			return m.setListQuery(dropLastRune(m.listSearchQuery))
		} else {
			m.repoSearchQuery = dropLastRune(m.repoSearchQuery)
			m.repoCursor = 0
			m.repoOffset = 0
		}
		m = m.rebuildDisplayed()
		return m, nil
	}
	// Pass navigation keys to handleKey so arrows/PgDn still work.
	if msg.Code == tea.KeyUp || msg.Code == tea.KeyDown ||
		tuikit.Matches(msg, keys.PgUp) || tuikit.Matches(msg, keys.PgDn) ||
		tuikit.Matches(msg, keys.Home) || tuikit.Matches(msg, keys.End) {
		return m.handleKey(msg)
	}
	return m.typeSearch(msg.Text)
}

// typeSearch appends typed or pasted text to the focused pane's live query.
func (m model) typeSearch(text string) (tea.Model, tea.Cmd) {
	if text == "" {
		return m, nil
	}
	if m.activePane == paneList {
		return m.setListQuery(m.listSearchQuery + text)
	}
	m.repoSearchQuery += text
	m.repoCursor = 0
	m.repoOffset = 0
	return m.rebuildDisplayed(), nil
}

// handlePaste feeds an active search; anywhere else a paste is ignored.
func (m model) handlePaste(msg tea.PasteMsg) (tea.Model, tea.Cmd) {
	if m.modal != nil || (!m.listSearchActive && !m.repoSearchActive) {
		return m, nil
	}
	return m.typeSearch(tuikit.PasteLine(msg.Content))
}

func (m model) activateSearch() (tea.Model, tea.Cmd) {
	if m.activePane == paneList {
		m.listSearchActive = true
		return m.setListQuery("")
	} else {
		m.repoSearchActive = true
		m.repoSearchQuery = ""
		m.repoCursor = 0
		m.repoOffset = 0
	}
	m = m.rebuildDisplayed()
	return m, nil
}

// setListQuery narrows the list pane and keeps the open list on the highlighted
// row: the best match while typing, the list already open once the query is
// empty. A selection pins the open list, so only the cursor may move then.
func (m model) setListQuery(query string) (tea.Model, tea.Cmd) {
	m.listSearchQuery = query
	m.listCursor = 0
	m.listOffset = 0
	m = m.rebuildDisplayed()
	if m.focusedList != nil && (query == "" || m.listFocusFrozen()) {
		for i := range m.displayedLists {
			if m.displayedLists[i].ID == m.focusedList.ID {
				m.listCursor = i
				break
			}
		}
	}
	m = m.slideListOffset()
	cmd := (&m).openHighlightedList()
	return m, cmd
}

// openHighlightedList focuses the list under the cursor unless it is already
// open or a selection pins the open one.
func (m *model) openHighlightedList() tea.Cmd {
	if m.listFocusFrozen() || m.listCursor >= len(m.displayedLists) {
		return nil
	}
	if m.focusedList != nil && m.focusedList.ID == m.displayedLists[m.listCursor].ID {
		return nil
	}
	return m.focusList(m.listCursor)
}

func (m model) rebuildDisplayed() model {
	repos := m.currentRepos()
	unlistedCount := m.unlistedRepoCount()
	// Sort a copy: m.lists keeps server order and focusedList points into it.
	lists := slices.Clone(m.lists)
	sortStarLists(lists, m.sortLists)
	if m.listSearchQuery == "" {
		m.displayedLists = withVirtualLists(lists, unlistedCount)
	} else {
		m.displayedLists = search.FilterStarLists(
			withVirtualLists(lists, unlistedCount),
			m.listSearchQuery,
		)
	}
	m.displayedRepos = m.deriveRepos(repos)
	return m
}

// deriveRepos is the single derivation of the repo pane rows: a sorted copy
// of repos under the active key, narrowed by any non-empty search query
// (typed or committed with enter).
func (m model) deriveRepos(repos []domain.Repository) []domain.Repository {
	sorted := sortedRepos(repos, m.sortRepos)
	if m.repoSearchQuery == "" {
		return sorted
	}
	return search.FilterRepositories(sorted, m.repoSearchQuery)
}

func withVirtualLists(lists []domain.StarList, unlistedCount int) []domain.StarList {
	displayed := make([]domain.StarList, 0, len(lists)+1)
	unlisted := unlistedVirtualList()
	unlisted.RepoCount = unlistedCount
	displayed = append(displayed, unlisted)
	displayed = append(displayed, lists...)
	return displayed
}

func dropLastRune(s string) string {
	_, size := utf8.DecodeLastRuneInString(s)
	if size == 0 {
		return s
	}
	return s[:len(s)-size]
}
