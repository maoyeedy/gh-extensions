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
		m.input.SetValue("")
		m.input.Blur()
		if activeList {
			m.listSearchActive = false
			return m.setListQuery("")
		}
		m.repoSearchActive = false
		m = m.clearRepoQuery()
		return m, nil
	case tuikit.Matches(msg, keys.Enter):
		m.input.Blur()
		if activeList {
			m.listSearchActive = false
		} else {
			m.repoSearchActive = false
		}
		return m, nil
	case msg.Code == tea.KeyUp || msg.Code == tea.KeyDown ||
		tuikit.Matches(msg, keys.PgUp) || tuikit.Matches(msg, keys.PgDn) ||
		tuikit.Matches(msg, keys.Home) || tuikit.Matches(msg, keys.End):
		return m.handleKey(msg)
	}
	before := m.input.Value()
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	if m.input.Value() != before {
		next, c := m.applyInputQuery()
		return next, tea.Batch(cmd, c)
	}
	return m, cmd
}

// applyInputQuery copies the text input's value (at the cursor) into the
// focused pane's query and rebuilds the lists.
func (m model) applyInputQuery() (tea.Model, tea.Cmd) {
	if m.activePane == paneList {
		return m.setListQuery(m.input.Value())
	}
	m.repoSearchQuery = m.input.Value()
	m.repoCursor = 0
	m.repoOffset = 0
	return m.rebuildDisplayed(), nil
}

// clearRepoQuery clears the repo search and keeps the row that was selected
// while it was filtered.
func (m model) clearRepoQuery() model {
	keep := ""
	if m.repoCursor >= 0 && m.repoCursor < len(m.displayedRepos) {
		keep = m.displayedRepos[m.repoCursor].NameWithOwner
	}
	m.repoSearchQuery = ""
	m.repoCursor = 0
	m.repoOffset = 0
	m = m.rebuildDisplayed()
	if keep != "" {
		for i, r := range m.displayedRepos {
			if r.NameWithOwner == keep {
				m.repoCursor = i
				m = m.slideRepoOffset()
				break
			}
		}
	}
	return m
}

// endSearchInput ends live search input on whichever pane had it, keeping the
// query as a committed filter.
func (m model) endSearchInput() model {
	if !m.listSearchActive && !m.repoSearchActive {
		return m
	}
	m.listSearchActive = false
	m.repoSearchActive = false
	m.input.Blur()
	return m
}

func (m model) handlePaste(msg tea.PasteMsg) (tea.Model, tea.Cmd) {
	if m.modal != nil || (!m.listSearchActive && !m.repoSearchActive) {
		return m, nil
	}
	line := tuikit.PasteLine(msg.Content)
	if line == "" {
		return m, nil
	}
	before := m.input.Value()
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(tea.PasteMsg{Content: line})
	if m.input.Value() != before {
		next, c := m.applyInputQuery()
		return next, tea.Batch(cmd, c)
	}
	return m, cmd
}

func (m model) activateSearch() (tea.Model, tea.Cmd) {
	m.input.SetValue("")
	m.input.Focus()
	if m.activePane == paneList {
		m.listSearchActive = true
		return m.setListQuery("")
	}
	m.repoSearchActive = true
	m.repoSearchQuery = ""
	m.repoCursor = 0
	m.repoOffset = 0
	m = m.rebuildDisplayed()
	return m, nil
}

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
	lists := m.filterHiddenLists(slices.Clone(m.lists), m.now())
	sortStarLists(lists, m.sortLists)
	if m.listSearchQuery == "" {
		m.displayedLists = withVirtualLists(lists, unlistedCount)
	} else {
		m.displayedLists = search.FilterStarLists(withVirtualLists(lists, unlistedCount), m.listSearchQuery)
	}
	m.displayedRepos = m.deriveRepos(repos)
	return m
}

func (m model) deriveRepos(repos []domain.Repository) []domain.Repository {
	if m.focusedList != nil {
		repos = m.filterHiddenRepos(m.focusedList.ID, repos, m.now())
	}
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
