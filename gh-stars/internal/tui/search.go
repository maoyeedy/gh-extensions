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
			m.listSearchQuery = ""
			m.listCursor = 0
			m.listOffset = 0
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
			m.listSearchQuery = dropLastRune(m.listSearchQuery)
			m.listCursor = 0
			m.listOffset = 0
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
	if msg.Text != "" {
		if activeList {
			m.listSearchQuery += msg.Text
			m.listCursor = 0
			m.listOffset = 0
		} else {
			m.repoSearchQuery += msg.Text
			m.repoCursor = 0
			m.repoOffset = 0
		}
		m = m.rebuildDisplayed()
	}
	return m, nil
}

func (m model) activateSearch() (tea.Model, tea.Cmd) {
	if m.activePane == paneList {
		m.listSearchActive = true
		m.listSearchQuery = ""
		m.listCursor = 0
		m.listOffset = 0
	} else {
		m.repoSearchActive = true
		m.repoSearchQuery = ""
		m.repoCursor = 0
		m.repoOffset = 0
	}
	m = m.rebuildDisplayed()
	return m, nil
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
