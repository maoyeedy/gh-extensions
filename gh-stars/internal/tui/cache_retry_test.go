package tui

import (
	"errors"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// TestFailedRepoLoadRetriedOnRefocus: coming back to a list whose repo load
// failed tries once more without ctrl+r.
func TestFailedRepoLoadRetriedOnRefocus(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	m := newLoadedModel(t, svc)
	gen := m.preloader.generation
	m = updateWithMsg(m, reposLoadedMsg{err: errors.New("offline"), listID: "UL_1", gen: gen})
	entry := m.preloader.cache["UL_1"]
	if entry == nil || entry.state != repoCacheError {
		t.Fatalf("setup cache entry = %+v, want error", entry)
	}

	m = updateWithMsg(m, specialKey(tea.KeyDown))
	next, cmd := m.Update(specialKey(tea.KeyUp))
	m2 := next.(model)
	if m2.focusedList == nil || m2.focusedList.ID != "UL_1" {
		t.Fatalf("focusedList = %v, want UL_1", m2.focusedList)
	}
	if cmd == nil {
		t.Fatal("returning focus to a failed list should start a retry")
	}
	entry = m2.preloader.cache["UL_1"]
	if entry == nil || entry.state != repoCacheLoading {
		t.Fatalf("cache entry after refocus = %+v, want loading", entry)
	}
	if _, ok := m2.preloader.preloadCancels["UL_1"]; !ok {
		t.Error("retry should hold a preload slot for UL_1")
	}
}

// TestFailedRepoLoadRetriedOnEnteringRepoPane: focusing the repo pane for a
// failed list also tries once more.
func TestFailedRepoLoadRetriedOnEnteringRepoPane(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	m := newLoadedModel(t, svc)
	gen := m.preloader.generation
	m = updateWithMsg(m, reposLoadedMsg{err: errors.New("offline"), listID: "UL_1", gen: gen})

	next, cmd := m.Update(specialKey(tea.KeyRight))
	m2 := next.(model)
	if m2.activePane != paneDetail {
		t.Fatalf("activePane = %v, want paneDetail", m2.activePane)
	}
	if cmd == nil {
		t.Fatal("entering the repo pane of a failed list should retry")
	}
	entry := m2.preloader.cache["UL_1"]
	if entry == nil || entry.state != repoCacheLoading {
		t.Fatalf("cache entry after entering pane = %+v, want loading", entry)
	}
}

// TestSchedulePreloadRetriesErrorEntry: a queued failed list is loaded again,
// not skipped forever.
func TestSchedulePreloadRetriesErrorEntry(t *testing.T) {
	t.Parallel()
	m := newLoadedModel(t, threeListsSvc())
	m.preloader.preloadCancels = nil
	m.preloader.queue = []string{"UL_1"}
	m.preloader.setCacheEntry("UL_1", &repoCacheEntry{
		state: repoCacheError,
		err:   errors.New("offline"),
		gen:   m.preloader.generation,
	})
	cmd := m.preloader.schedulePreload(m.ctx, m.svc)
	if cmd == nil {
		t.Fatal("schedulePreload should retry a queued error entry")
	}
	entry := m.preloader.cache["UL_1"]
	if entry == nil || entry.state != repoCacheLoading {
		t.Fatalf("cache entry = %+v, want loading", entry)
	}
}
