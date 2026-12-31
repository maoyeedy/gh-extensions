package tui

import (
	tea "charm.land/bubbletea/v2"
)

func (m model) handleReposLoaded(msg reposLoadedMsg) (tea.Model, tea.Cmd) {
	if msg.gen != m.preloader.generation {
		return m, nil // stale: drop
	}
	listID := msg.listID
	// Free the preload slot before any early return so a dropped response
	// (entry invalidated by a mutation, say) cannot leak it.
	m.preloader.finishPreload(listID)
	// Cancelled loads have their cache entry removed, so this response is stale.
	if e, ok := m.preloader.cache[listID]; !ok || e.state != repoCacheLoading {
		return m, m.preloader.schedulePreload(m.ctx, m.svc)
	}
	if msg.err != nil {
		m.preloader.setCacheEntry(listID, &repoCacheEntry{
			state: repoCacheError,
			err:   msg.err,
			gen:   msg.gen,
		})
	} else {
		now := m.now()
		(&m).pruneHidden(now)
		present := make(map[string]struct{}, len(msg.repos))
		for _, repo := range msg.repos {
			present[repo.NameWithOwner] = struct{}{}
		}
		(&m).clearHiddenReposAbsent(listID, present, now)
		repos := m.filterHiddenRepos(listID, msg.repos, now)
		msg.repos = repos
		entry := &repoCacheEntry{state: repoCacheLoaded, repos: repos, gen: msg.gen}
		m.preloader.setCacheEntry(listID, entry)
		if listID == virtualUnlistedListID {
			m.syncUnlistedCount()
		}
		if m.focusedList != nil && listID == m.focusedList.ID {
			m.populateDisplayedRepos(entry.repos)
		}
		// Refresh focusedList pointer only if this load is for the focused list.
		if m.focusedList != nil && m.focusedList.ID == listID {
			for i := range m.lists {
				if m.lists[i].ID == listID {
					m.focusedList = &m.lists[i]
					break
				}
			}
		}
		// Drop selected keys that no longer exist in the refreshed repo list.
		if len(m.selected) > 0 {
			repos := m.currentRepos()
			existing := make(map[string]struct{}, len(repos))
			for _, r := range repos {
				existing[r.NameWithOwner] = struct{}{}
			}
			for nwo := range m.selected {
				if _, ok := existing[nwo]; !ok {
					delete(m.selected, nwo)
				}
			}
		}
	}

	cmds := []tea.Cmd{
		m.preloader.schedulePreload(m.ctx, m.svc),
	}
	// Asynchronously enrich repos with StarredAt so the detail modal shows
	// "Starred:" instead of "-". Star List items don't carry viewer star time;
	// MergeStarredAt fills it in from ListStarredRepositories (cached per gen).
	// Unlisted repos already come from ListStarredRepositories with StarredAt.
	if msg.err == nil && listID != virtualUnlistedListID {
		cmds = append(cmds, enrichStarredAtCmd(
			m.ctx, m.svc, m.preloader, msg.listID, msg.repos, msg.gen,
		))
	}
	return m, tea.Batch(cmds...)
}

func (m model) handleStarredAtEnriched(msg starredAtEnrichedMsg) (tea.Model, tea.Cmd) {
	if msg.gen != m.preloader.generation {
		return m, nil
	}
	if msg.err != nil {
		return m, nil
	}
	// If this enrichment targeted a specific list, update its cached repos.
	if msg.listID != "" {
		e, ok := m.preloader.cache[msg.listID]
		if !ok || e.state != repoCacheLoaded {
			return m, nil
		}
		repos := m.filterHiddenRepos(msg.listID, msg.repos, m.now())
		// Update the cached entry with starredAt-enriched repos.
		m.preloader.cache[msg.listID] = &repoCacheEntry{
			state: repoCacheLoaded,
			repos: repos,
			gen:   msg.gen,
		}
		// Refresh displayed repos if this is the focused list.
		if m.focusedList != nil && msg.listID == m.focusedList.ID {
			m.refreshDisplayedRepos(repos)
		}
	}
	return m, nil
}
