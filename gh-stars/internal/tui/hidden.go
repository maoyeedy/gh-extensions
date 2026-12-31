package tui

import (
	"time"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
)

// removedHideTTL is how long a successful removal stays hidden if GitHub's
// reads keep returning the old state.
const removedHideTTL = 30 * time.Second

func (m *model) hideRemovedList(listID string) {
	if listID == "" {
		return
	}
	if m.hiddenLists == nil {
		m.hiddenLists = make(map[string]time.Time)
	}
	m.hiddenLists[listID] = m.now()
}

func (m *model) hideRemovedRepo(listID, nwo string) {
	if listID == "" || nwo == "" {
		return
	}
	if m.hiddenRepos == nil {
		m.hiddenRepos = make(map[string]map[string]time.Time)
	}
	if m.hiddenRepos[listID] == nil {
		m.hiddenRepos[listID] = make(map[string]time.Time)
	}
	m.hiddenRepos[listID][nwo] = m.now()
}

func hiddenStillActive(removedAt, now time.Time) bool {
	return now.Before(removedAt.Add(removedHideTTL))
}

// pruneHidden drops tombstones whose window has passed.
func (m *model) pruneHidden(now time.Time) {
	for id, at := range m.hiddenLists {
		if !hiddenStillActive(at, now) {
			delete(m.hiddenLists, id)
		}
	}
	for listID, repos := range m.hiddenRepos {
		for nwo, at := range repos {
			if !hiddenStillActive(at, now) {
				delete(repos, nwo)
			}
		}
		if len(repos) == 0 {
			delete(m.hiddenRepos, listID)
		}
	}
}

func (m model) listHidden(id string, now time.Time) bool {
	at, ok := m.hiddenLists[id]
	return ok && hiddenStillActive(at, now)
}

func (m model) repoHidden(listID, nwo string, now time.Time) bool {
	repos := m.hiddenRepos[listID]
	if repos == nil {
		return false
	}
	at, ok := repos[nwo]
	return ok && hiddenStillActive(at, now)
}

// clearHiddenListsAbsent drops a list tombstone once a load no longer carries
// the list, so a later re-add is not hidden.
func (m *model) clearHiddenListsAbsent(present map[string]struct{}, now time.Time) {
	for id, at := range m.hiddenLists {
		if !hiddenStillActive(at, now) {
			delete(m.hiddenLists, id)
			continue
		}
		if _, ok := present[id]; !ok {
			delete(m.hiddenLists, id)
		}
	}
}

func (m *model) clearHiddenReposAbsent(listID string, present map[string]struct{}, now time.Time) {
	repos := m.hiddenRepos[listID]
	if len(repos) == 0 {
		return
	}
	for nwo, at := range repos {
		if !hiddenStillActive(at, now) {
			delete(repos, nwo)
			continue
		}
		if _, ok := present[nwo]; !ok {
			delete(repos, nwo)
		}
	}
	if len(repos) == 0 {
		delete(m.hiddenRepos, listID)
	}
}

func (m model) filterHiddenLists(lists []domain.StarList, now time.Time) []domain.StarList {
	if len(m.hiddenLists) == 0 {
		return lists
	}
	out := make([]domain.StarList, 0, len(lists))
	for _, list := range lists {
		if m.listHidden(list.ID, now) {
			continue
		}
		out = append(out, list)
	}
	return out
}

func (m model) filterHiddenRepos(listID string, repos []domain.Repository, now time.Time) []domain.Repository {
	if len(m.hiddenRepos[listID]) == 0 {
		return repos
	}
	out := make([]domain.Repository, 0, len(repos))
	for _, repo := range repos {
		if m.repoHidden(listID, repo.NameWithOwner, now) {
			continue
		}
		out = append(out, repo)
	}
	return out
}
