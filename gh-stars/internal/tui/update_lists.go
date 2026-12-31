package tui

import (
	tea "charm.land/bubbletea/v2"
)

func (m model) handleListsLoaded(msg listsLoadedMsg) (tea.Model, tea.Cmd) {
	if msg.gen != m.listsGen {
		return m, nil // stale: drop
	}
	now := m.now()
	(&m).pruneHidden(now)
	present := make(map[string]struct{}, len(msg.lists))
	for _, list := range msg.lists {
		present[list.ID] = struct{}{}
	}
	(&m).clearHiddenListsAbsent(present, now)

	var previousFocusedID string
	if m.focusedList != nil {
		previousFocusedID = m.focusedList.ID
	}
	m.lists = m.filterHiddenLists(msg.lists, now)
	m.err = nil
	m.listsLoading = false
	m = m.rebuildDisplayed()
	if m.listCursor >= len(m.displayedLists) && len(m.displayedLists) > 0 {
		m.listCursor = len(m.displayedLists) - 1
	}
	// Eager initial load: preserve the previous first-real-list focus when
	// real lists exist; otherwise focus the virtual Unlisted entry.
	if m.focusedList == nil && len(m.displayedLists) > 0 {
		focusIdx := 0
		if len(m.lists) > 0 {
			for i, list := range m.displayedLists {
				if list.ID == m.lists[0].ID {
					focusIdx = i
					break
				}
			}
		}
		m.repoCursor = 0
		m.repoOffset = 0
		m.selected = nil
		// Build the preload queue from real list IDs, then Unlisted at the tail
		// so Unlisted reuses the cached real-list and starred fetches.
		// Put the focused list first (it gets the first slot).
		m.preloader.queue = make([]string, 0, len(m.lists)+1)
		m.preloader.queue = append(m.preloader.queue, m.displayedLists[focusIdx].ID)
		for _, l := range m.lists {
			if l.ID != m.displayedLists[focusIdx].ID {
				m.preloader.queue = append(m.preloader.queue, l.ID)
			}
		}
		if m.displayedLists[focusIdx].ID != virtualUnlistedListID {
			m.preloader.queue = append(m.preloader.queue, virtualUnlistedListID)
		}
		preloadCmd := (&m).focusList(focusIdx)
		enrichCmd := enrichStarredAtCmd(m.ctx, m.svc, m.preloader, "", nil, m.preloader.generation)
		return m, tea.Batch(preloadCmd, enrichCmd)
	}
	if previousFocusedID != "" {
		for i, list := range m.displayedLists {
			if list.ID == previousFocusedID {
				m.listCursor = i
				cmd := (&m).focusList(i)
				return m, cmd
			}
		}
		if len(m.displayedLists) > 0 {
			m.listCursor = 0
			cmd := (&m).focusList(0)
			return m, cmd
		}
		m.focusedList = nil
		m.displayedRepos = nil
		m.repoCursor = 0
		m.repoOffset = 0
		m.selected = nil
	}
	return m, nil
}
