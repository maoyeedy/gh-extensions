package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
)

func TestCursorMoveUsesCacheNoNewCmd(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	m := newTestModel(svc)
	m = updateWithMsg(m, listsLoadedMsg{lists: svc.lists})

	// Pre-populate cache for all three lists so no loads are needed.
	reposA := []domain.Repository{{ID: "A_1", NameWithOwner: "owner/a-list-repo"}}
	reposB := []domain.Repository{{ID: "B_1", NameWithOwner: "owner/b-list-repo"}}
	reposC := []domain.Repository{{ID: "C_1", NameWithOwner: "owner/c-list-repo"}}
	m = updateWithMsg(
		m,
		reposLoadedMsg{repos: reposA, listID: m.lists[0].ID, gen: m.preloader.generation},
	)
	m = updateWithMsg(
		m,
		reposLoadedMsg{repos: reposB, listID: m.lists[1].ID, gen: m.preloader.generation},
	)
	m = updateWithMsg(
		m,
		reposLoadedMsg{repos: reposC, listID: m.lists[2].ID, gen: m.preloader.generation},
	)

	// All lists are cached now; reset cursor to 0 and ensure list pane is active.
	m.activePane = paneList
	m.listCursor = 0
	inflightBefore := m.preloader.inFlight()

	// Move cursor down -- should use cache, no new load.
	next, _ := m.Update(specialKey(tea.KeyDown))
	m2 := next.(model)

	if m2.preloader.inFlight() != inflightBefore {
		t.Errorf(
			"preloadInFlight changed from %d to %d after cursor move to cached list",
			inflightBefore, m2.preloader.inFlight(),
		)
	}
	// displayedRepos should be populated from the cache for lists[1].
	if len(m2.displayedRepos) == 0 {
		t.Error("displayedRepos should be populated from cache after cursor move")
	}
	if m2.listCursor != 1 {
		t.Errorf("listCursor = %d, want 1", m2.listCursor)
	}
}

// TestCursorMoveIdleListSchedulesLoad verifies that moving the cursor to an idle
// list (no cache entry) creates a repoCacheLoading entry and increments
// preloadInFlight.
func TestCursorMoveIdleListSchedulesLoad(t *testing.T) {
	t.Parallel()
	m := newLoadedModelWithRepos(t, threeListsSvc())
	// Remove loading/loaded entries for UL_2 and UL_3 (simulate idle).
	delete(m.preloader.cache, m.lists[1].ID)
	delete(m.preloader.cache, m.lists[2].ID)
	m.preloader.preloadCancels = nil
	m.preloader.queue = nil

	m.activePane = paneList
	m.listCursor = 1
	inflightBefore := m.preloader.inFlight()

	// Move down to lists[1] which has no cache entry.
	m2 := updateWithMsg(m, specialKey(tea.KeyDown))

	cacheEntry := m2.preloader.cache[m2.lists[1].ID]
	if cacheEntry == nil {
		t.Fatal("repoCache entry for list[1] should exist after cursor move to idle list")
	}
	if cacheEntry.state != repoCacheLoading {
		t.Errorf("cache entry state = %d, want repoCacheLoading", cacheEntry.state)
	}
	if m2.preloader.inFlight() <= inflightBefore {
		t.Errorf(
			"preloadInFlight did not increase: before=%d after=%d",
			inflightBefore, m2.preloader.inFlight(),
		)
	}
}

func TestCursorMoveToCachedListKeepsLoadedState(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	m := newLoadedModel(t, svc)
	m.preloader.setCacheEntry(svc.lists[1].ID, &repoCacheEntry{
		state: repoCacheLoaded,
		repos: []domain.Repository{{ID: "R_2", NameWithOwner: "owner/basic"}},
		gen:   m.preloader.generation,
	})
	m.activePane = paneList
	m.listCursor = 0

	m2 := updateWithMsg(m, specialKey(tea.KeyDown))

	entry := m2.preloader.cache[svc.lists[1].ID]
	if entry == nil {
		t.Fatal("cache entry should exist after focusing cached list")
	}
	if entry.state != repoCacheLoaded {
		t.Fatalf("cache state = %d, want repoCacheLoaded (already cached)", entry.state)
	}
}
