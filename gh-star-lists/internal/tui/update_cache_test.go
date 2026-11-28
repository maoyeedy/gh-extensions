package tui

import (
	"testing"

	"github.com/maoyeedy/gh-extensions/gh-star-lists/internal/domain"
)

// TestLoadingCountTracksEntries verifies the preloader's counter follows every
// transition that starts or ends a load, so anyPendingInCache stays exact
// without scanning the cache.
func TestLoadingCountTracksEntries(t *testing.T) {
	t.Parallel()
	p := newPreloader()
	key1 := "UL_1"
	key2 := "UL_2"
	key3 := "UL_3"
	key4 := "UL_4"

	p.setCacheEntry(key1, &repoCacheEntry{state: repoCacheLoading})
	p.setCacheEntry(key2, &repoCacheEntry{state: repoCacheLoading})
	if p.loadingCount != 2 {
		t.Fatalf("loadingCount after two loads = %d, want 2", p.loadingCount)
	}
	if !p.anyPendingInCache() {
		t.Fatal("anyPendingInCache should be true while entries are loading")
	}

	p.deleteCacheEntry(key1)
	if p.loadingCount != 1 {
		t.Fatalf("loadingCount after cancel/delete = %d, want 1", p.loadingCount)
	}

	p.setCacheEntry(key2, &repoCacheEntry{state: repoCacheError})
	if p.loadingCount != 0 {
		t.Fatalf("loadingCount after error transition = %d, want 0", p.loadingCount)
	}

	p.setCacheEntry(key3, &repoCacheEntry{state: repoCacheLoading})
	p.setCacheEntry(key3, &repoCacheEntry{state: repoCacheLoaded})
	if p.loadingCount != 0 {
		t.Fatalf("loadingCount after loaded transition = %d, want 0", p.loadingCount)
	}

	p.setCacheEntry(key4, &repoCacheEntry{state: repoCacheLoading})
	p.clear()
	if p.loadingCount != 0 {
		t.Fatalf("loadingCount after clear = %d, want 0", p.loadingCount)
	}
	if p.anyPendingInCache() {
		t.Fatal("anyPendingInCache should be false after clear")
	}
}

// TestRepoCacheEntryWrittenOnLoad verifies that a fresh reposLoadedMsg writes a
// repoCacheLoaded entry and currentRepos() reflects the loaded data.
func TestRepoCacheEntryWrittenOnLoad(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	m2 := newLoadedModelWithRepos(t, svc)

	key := m2.lists[0].ID
	entry := m2.preloader.cache[key]
	if entry == nil {
		t.Fatal("repoCache entry should exist after reposLoadedMsg")
	}
	if entry.state != repoCacheLoaded {
		t.Errorf("entry.state = %d, want repoCacheLoaded", entry.state)
	}
	got := m2.currentRepos()
	if len(got) != len(svc.repos) {
		t.Fatalf("currentRepos len = %d, want %d", len(got), len(svc.repos))
	}
	for i := range got {
		if got[i].NameWithOwner != svc.repos[i].NameWithOwner {
			t.Errorf(
				"currentRepos[%d] = %q, want %q",
				i,
				got[i].NameWithOwner,
				svc.repos[i].NameWithOwner,
			)
		}
	}
}

func TestAnyPendingUsesLoadingCount(t *testing.T) {
	t.Parallel()
	svc := &fakeService{}
	m := newTestModel(svc)
	// newTestModel sets listsLoading=true; clear it so we can test repoCache alone.
	m.listsLoading = false

	if m.anyPending() {
		t.Error("anyPending should be false with empty cache and no flags set")
	}

	// Write a loading entry.
	key := "UL_1"
	m.preloader.setCacheEntry(key, &repoCacheEntry{state: repoCacheLoading})

	if !m.anyPending() {
		t.Error("anyPending should be true when a repoCacheLoading entry exists")
	}

	// Mark it loaded.
	m.preloader.setCacheEntry(key, &repoCacheEntry{state: repoCacheLoaded})

	if m.anyPending() {
		t.Error("anyPending should be false after entry transitions to repoCacheLoaded")
	}
}

func TestStaleLoadDropped(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	m := newLoadedModel(t, svc)

	initialRepos := []domain.Repository{{ID: "R_init", NameWithOwner: "owner/init"}}
	m.displayedRepos = initialRepos

	// Test 1: stale generation.
	staleMsg := reposLoadedMsg{
		repos:  svc.repos,
		listID: m.focusedList.ID,
		gen:    999,
	}
	m2 := updateWithMsg(m, staleMsg)

	key := m.focusedList.ID
	if e := m2.preloader.cache[key]; e != nil && e.state == repoCacheLoaded {
		t.Error("stale reposLoadedMsg (gen=999) should not create a loaded cache entry")
	}
	if len(m2.displayedRepos) != 1 || m2.displayedRepos[0].NameWithOwner != "owner/init" {
		t.Error("displayedRepos should be unchanged after stale reposLoadedMsg")
	}

	// Test 2: cancelled load - cache entry removed, valid gen.
	delete(m2.preloader.cache, key)
	cancelledMsg := reposLoadedMsg{
		repos:  svc.repos,
		listID: m.focusedList.ID,
		gen:    m2.preloader.generation,
	}
	m3 := updateWithMsg(m2, cancelledMsg)

	if e := m3.preloader.cache[key]; e != nil && e.state == repoCacheLoaded {
		t.Error("reposLoadedMsg for cancelled load (removed cache entry) should be dropped")
	}
	if len(m3.displayedRepos) != 1 || m3.displayedRepos[0].NameWithOwner != "owner/init" {
		t.Error("displayedRepos should be unchanged after cancelled-load reposLoadedMsg")
	}
}
