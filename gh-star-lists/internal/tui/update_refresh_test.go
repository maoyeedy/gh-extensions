package tui

import (
	"context"
	"testing"
	"time"

	"github.com/maoyeedy/gh-extensions/gh-star-lists/internal/domain"
	"github.com/maoyeedy/gh-extensions/gh-star-lists/internal/githubapi"
)

func TestRefreshCallsInvalidate(t *testing.T) {
	t.Parallel()
	svc := &fakeInvalidatableService{
		fakeService: fakeService{
			lists: []domain.StarList{{ID: "UL_1", Name: "Go Tools"}},
		},
	}
	m := newTestModel(svc)
	m = updateWithMsg(m, listsLoadedMsg{lists: svc.lists})

	updateWithMsg(m, ctrlKey('r'))

	if svc.invalidateCalls != 1 {
		t.Errorf("Invalidate calls = %d, want 1", svc.invalidateCalls)
	}
}

func TestRefreshBumpsGenerationAndClearsCache(t *testing.T) {
	t.Parallel()
	m := newLoadedModel(t, threeListsSvc())

	// Populate cache with a loaded entry.
	m.preloader.cache["UL_1"] = &repoCacheEntry{state: repoCacheLoaded}
	genBefore := m.preloader.generation

	m2 := updateWithMsg(m, ctrlKey('r'))

	if m2.preloader.generation != genBefore+1 {
		t.Errorf("generation = %d, want %d after ctrl+r", m2.preloader.generation, genBefore+1)
	}
	if len(m2.preloader.cache) != 0 {
		t.Errorf("repoCache len = %d, want 0 after ctrl+r", len(m2.preloader.cache))
	}
	if !m2.listsLoading {
		t.Error("listsLoading should be true after ctrl+r")
	}
}

// TestRefreshPropagatesToRealCacheService wires the production cacheService
// (the wrapper githubapi.NewProductionService installs for the TUI) and verifies
// that ctrl+r reaches its Invalidate, so the reload refetches instead of hitting
// the cache.
func TestRefreshPropagatesToRealCacheService(t *testing.T) {
	t.Parallel()

	inner := &fakeService{lists: []domain.StarList{{ID: "UL_1", Name: "Go Tools"}}}
	svc := githubapi.NewCacheServiceWithOptions(
		inner,
		githubapi.CacheOptions{TTL: time.Minute},
	)

	// Prime the cache and prove it serves hits.
	if _, err := svc.ListStarLists(context.Background()); err != nil {
		t.Fatalf("prime ListStarLists: %v", err)
	}
	if _, err := svc.ListStarLists(context.Background()); err != nil {
		t.Fatalf("hit ListStarLists: %v", err)
	}
	if inner.listCalls != 1 {
		t.Fatalf("inner calls after prime + hit = %d, want 1", inner.listCalls)
	}

	m := newTestModel(svc)
	m = updateWithMsg(m, listsLoadedMsg{lists: inner.lists})
	_, cmd := m.Update(ctrlKey('r'))
	executeBatch(cmd)

	if inner.listCalls != 2 {
		t.Fatalf(
			"inner calls after refresh = %d, want 2 (refresh must invalidate the real cache)",
			inner.listCalls,
		)
	}
}
