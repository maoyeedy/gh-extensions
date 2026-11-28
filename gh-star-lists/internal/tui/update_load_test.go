package tui

import (
	"errors"
	"testing"
)

func TestListsLoadedPopulatesLists(t *testing.T) {
	t.Parallel()
	m2 := newLoadedModel(t, threeListsSvc())

	if len(m2.lists) != 3 {
		t.Fatalf("lists len = %d, want 3", len(m2.lists))
	}
	// Eager load: focusedList is set and anyPending is true (awaiting repos).
	if m2.focusedList == nil {
		t.Error("focusedList should be non-nil after eager initial load")
	}
	if !m2.anyPending() {
		t.Error("anyPending should be true after listsLoadedMsg (eager repo fetch in flight)")
	}
}

// TestReposLoadedPopulatesRepos verifies that receiving reposLoadedMsg
// populates the repo cache and resolves focusedList from the current lists.
// With the preloader, all three lists start loading after listsLoadedMsg, so
// we deliver all three responses to reach a fully idle state.
func TestReposLoadedPopulatesRepos(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	m := newTestModel(svc)
	m = updateWithMsg(m, listsLoadedMsg{lists: svc.lists})
	m.activePane = paneDetail

	// Deliver repos for all lists (including Unlisted) so preloading completes and anyPending is false.
	m2 := updateWithMsg(m, reposLoadedMsg{repos: svc.repos, listID: "UL_1"})
	m2 = updateWithMsg(m2, reposLoadedMsg{repos: svc.repos, listID: "UL_2"})
	m2 = updateWithMsg(m2, reposLoadedMsg{repos: svc.repos, listID: "UL_3"})
	m2 = updateWithMsg(m2, reposLoadedMsg{repos: nil, listID: virtualUnlistedListID})

	if len(m2.currentRepos()) != 2 {
		t.Fatalf("currentRepos len = %d, want 2", len(m2.currentRepos()))
	}
	if m2.anyPending() {
		t.Error("anyPending should be false after all reposLoadedMsg delivered")
	}
	if m2.focusedList == nil || m2.focusedList.ID != "UL_1" {
		t.Errorf("focusedList = %v, want ID UL_1", m2.focusedList)
	}
}

// TestErrMsgSetsError verifies that errMsg sets the error field.
func TestErrMsgSetsError(t *testing.T) {
	t.Parallel()
	svc := &fakeService{}
	m := newTestModel(svc)

	sentinel := errors.New("boom")
	m2 := updateWithMsg(m, errMsg{err: sentinel})

	if !errors.Is(m2.err, sentinel) {
		t.Errorf("err = %v, want %v", m2.err, sentinel)
	}
	if m2.anyPending() {
		t.Error("anyPending should be false after errMsg")
	}
}
