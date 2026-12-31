package tui

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
)

func repoShown(repos []domain.Repository, nwo string) bool {
	for _, repo := range repos {
		if repo.NameWithOwner == nwo {
			return true
		}
	}
	return false
}

func listShown(lists []domain.StarList, id string) bool {
	for _, list := range lists {
		if list.ID == id {
			return true
		}
	}
	return false
}

func findMutationDone(msgs []tea.Msg) (mutationDoneMsg, bool) {
	for _, msg := range msgs {
		if done, ok := msg.(mutationDoneMsg); ok {
			return done, true
		}
	}
	return mutationDoneMsg{}, false
}

func findBulkDone(msgs []tea.Msg) (bulkDoneMsg, bool) {
	for _, msg := range msgs {
		if done, ok := msg.(bulkDoneMsg); ok {
			return done, true
		}
	}
	return bulkDoneMsg{}, false
}

func repoRemovalFixture(t *testing.T, now *time.Time, repos []domain.Repository) (model, *repoMutationFakeService) {
	t.Helper()
	svc := &repoMutationFakeService{}
	svc.lists = []domain.StarList{{ID: "UL_1", Name: "zeta", RepoCount: len(repos)}}
	svc.repos = repos
	svc.membershipsResult.repoID = "R_1"
	svc.membershipsResult.listIDs = []string{"UL_1"}
	m := newLoadedModelWithClock(t, svc, func() time.Time { return *now })
	m.width, m.height = 120, 30
	m = updateWithMsg(m, reposLoadedMsg{
		repos: svc.repos, listID: "UL_1", gen: m.preloader.generation,
	})
	m.activePane = paneDetail
	m.focusedList = &m.lists[0]
	return m, svc
}

func feedRepoLoad(m model, repos []domain.Repository) model {
	const listID = "UL_1"
	m.preloader.setCacheEntry(listID, &repoCacheEntry{
		state: repoCacheLoading,
		gen:   m.preloader.generation,
	})
	return updateWithMsg(m, reposLoadedMsg{
		repos: repos, listID: listID, gen: m.preloader.generation,
	})
}

// TestRemovedRepoHiddenFromStaleLoadThenCleared: a successful single remove
// stays hidden through the immediate stale read, and a read that no longer
// carries it clears the tombstone so a later add shows again.
func TestRemovedRepoHiddenFromStaleLoadThenCleared(t *testing.T) {
	t.Parallel()
	now := fixedTestNow()
	svcRepos := []domain.Repository{
		{ID: "R_1", NameWithOwner: "owner/one"},
		{ID: "R_2", NameWithOwner: "owner/two"},
	}
	m, _ := repoRemovalFixture(t, &now, svcRepos)

	m = updateWithMsg(m, ctrlKey('d'))
	next, cmd := m.Update(keyPress('y'))
	m = next.(model)
	done, ok := findMutationDone(executeBatch(cmd))
	if !ok || done.err != nil {
		t.Fatalf("mutation result = %+v ok=%v", done, ok)
	}
	m = updateWithMsg(m, done)

	if repoShown(m.displayedRepos, "owner/one") {
		t.Fatalf("removed repo still shown immediately: %+v", m.displayedRepos)
	}
	if !repoShown(m.displayedRepos, "owner/two") {
		t.Fatalf("remaining repo hidden immediately: %+v", m.displayedRepos)
	}

	// The read right after removal still sees GitHub's old state.
	m = feedRepoLoad(m, svcRepos)
	if repoShown(m.displayedRepos, "owner/one") {
		t.Fatalf("stale load brought removed repo back: %+v", m.displayedRepos)
	}
	if !repoShown(m.displayedRepos, "owner/two") {
		t.Fatalf("stale load dropped remaining repo: %+v", m.displayedRepos)
	}

	// A load that no longer has the repo clears the hide.
	fresh := []domain.Repository{{ID: "R_2", NameWithOwner: "owner/two"}}
	m = feedRepoLoad(m, fresh)
	if len(m.hiddenRepos["UL_1"]) != 0 {
		t.Fatalf("tombstone survived an absent load: %v", m.hiddenRepos["UL_1"])
	}

	// A later add elsewhere shows immediately, still inside the 30s window.
	readded := []domain.Repository{
		{ID: "R_1", NameWithOwner: "owner/one"},
		{ID: "R_2", NameWithOwner: "owner/two"},
	}
	m = feedRepoLoad(m, readded)
	if !repoShown(m.displayedRepos, "owner/one") {
		t.Fatalf("re-added repo stayed hidden after clearing: %+v", m.displayedRepos)
	}
}

// TestRemovedRepoHiddenAtMostThirtySeconds: stale reads hide the removed repo
// during the window and show what GitHub says once 30 seconds have passed.
func TestRemovedRepoHiddenAtMostThirtySeconds(t *testing.T) {
	t.Parallel()
	now := fixedTestNow()
	svcRepos := []domain.Repository{
		{ID: "R_1", NameWithOwner: "owner/one"},
		{ID: "R_2", NameWithOwner: "owner/two"},
	}
	m, _ := repoRemovalFixture(t, &now, svcRepos)
	m = updateWithMsg(m, ctrlKey('d'))
	next, cmd := m.Update(keyPress('y'))
	m = next.(model)
	done, ok := findMutationDone(executeBatch(cmd))
	if !ok || done.err != nil {
		t.Fatalf("mutation result = %+v ok=%v", done, ok)
	}
	m = updateWithMsg(m, done)

	now = now.Add(29 * time.Second)
	m = feedRepoLoad(m, svcRepos)
	if repoShown(m.displayedRepos, "owner/one") {
		t.Fatalf("removed repo shown before 30s: %+v", m.displayedRepos)
	}

	now = now.Add(time.Second) // 30s after removal
	m = feedRepoLoad(m, svcRepos)
	if !repoShown(m.displayedRepos, "owner/one") {
		t.Fatalf("removed repo still hidden at 30s: %+v", m.displayedRepos)
	}
}

// TestBulkRemovedReposHiddenFromStaleLoad: several removed repos stay hidden
// from the immediate stale read, and the 30s cap applies to them too.
func TestBulkRemovedReposHiddenFromStaleLoad(t *testing.T) {
	t.Parallel()
	now := fixedTestNow()
	svc := &repoMutationFakeService{}
	svc.lists = []domain.StarList{{ID: "UL_1", Name: "zeta", RepoCount: 3}}
	svc.repos = []domain.Repository{
		{ID: "R_1", NameWithOwner: "owner/one"},
		{ID: "R_2", NameWithOwner: "owner/two"},
		{ID: "R_3", NameWithOwner: "owner/three"},
	}
	m := newLoadedModelWithClock(t, svc, func() time.Time { return now })
	m.width, m.height = 120, 30
	m = updateWithMsg(m, reposLoadedMsg{
		repos: svc.repos, listID: "UL_1", gen: m.preloader.generation,
	})
	m.activePane = paneDetail
	m.focusedList = &m.lists[0]
	m.selected = map[string]struct{}{"owner/one": {}, "owner/two": {}}

	m = updateWithMsg(m, ctrlKey('d'))
	next, cmd := m.Update(keyPress('y'))
	m = next.(model)
	done, ok := findBulkDone(executeBatch(cmd))
	if !ok || done.succeeded != 2 || done.failed != 0 {
		t.Fatalf("bulk result = %+v ok=%v", done, ok)
	}
	m = updateWithMsg(m, done)

	m = feedRepoLoad(m, svc.repos)
	if repoShown(m.displayedRepos, "owner/one") || repoShown(m.displayedRepos, "owner/two") {
		t.Fatalf("bulk removed repos reappeared: %+v", m.displayedRepos)
	}
	if !repoShown(m.displayedRepos, "owner/three") {
		t.Fatalf("untouched repo missing: %+v", m.displayedRepos)
	}

	now = now.Add(30 * time.Second)
	m = feedRepoLoad(m, svc.repos)
	if !repoShown(m.displayedRepos, "owner/one") || !repoShown(m.displayedRepos, "owner/two") {
		t.Fatalf("bulk removed repos still hidden at 30s: %+v", m.displayedRepos)
	}
}

// TestBulkPartialRemovalHidesOnlySucceeded: failed repos stay visible, while
// the ones that succeeded stay hidden.
func TestBulkPartialRemovalHidesOnlySucceeded(t *testing.T) {
	t.Parallel()
	now := fixedTestNow()
	svc := threeListsSvc()
	m := newLoadedModelWithClock(t, svc, func() time.Time { return now })
	m.width, m.height = 120, 30
	m = updateWithMsg(m, reposLoadedMsg{
		repos: svc.repos, listID: "UL_1", gen: m.preloader.generation,
	})
	m.activePane = paneDetail
	m.focusedList = &m.lists[0]
	m.selected = map[string]struct{}{"owner/a-repo": {}, "owner/b-repo": {}}

	m = updateWithMsg(m, bulkDoneMsg{
		verb:       "removed",
		succeeded:  1,
		failed:     1,
		failedNWOs: []string{"owner/b-repo"},
	})
	if repoShown(m.displayedRepos, "owner/a-repo") {
		t.Fatalf("succeeded removal still visible: %+v", m.displayedRepos)
	}
	if !repoShown(m.displayedRepos, "owner/b-repo") {
		t.Fatalf("failed removal should stay visible: %+v", m.displayedRepos)
	}
}

// TestDeletedListHiddenFromStaleLoadThenCleared: a deleted list stays hidden
// through stale list reads, clears when a read omits it, and later shows again.
func TestDeletedListHiddenFromStaleLoadThenCleared(t *testing.T) {
	t.Parallel()
	now := fixedTestNow()
	svc := &recordingFakeService{lists: []domain.StarList{
		{ID: "UL_1", Name: "zeta", RepoCount: 1},
		{ID: "UL_2", Name: "Alpha", RepoCount: 1},
	}}
	m := newLoadedModelWithClock(t, svc, func() time.Time { return now })
	m.width, m.height = 120, 30
	if m.focusedList == nil || m.focusedList.ID != "UL_1" {
		t.Fatalf("setup focusedList = %v, want UL_1", m.focusedList)
	}

	m = updateWithMsg(m, ctrlKey('d'))
	next, cmd := m.Update(keyPress('y'))
	m = next.(model)
	done, ok := findMutationDone(executeBatch(cmd))
	if !ok || done.err != nil {
		t.Fatalf("delete result = %+v ok=%v", done, ok)
	}
	m = updateWithMsg(m, done)
	if listShown(m.displayedLists, "UL_1") {
		t.Fatalf("deleted list still shown immediately: %+v", m.displayedLists)
	}

	m = updateWithMsg(m, listsLoadedMsg{lists: svc.lists, gen: m.listsGen})
	if listShown(m.displayedLists, "UL_1") {
		t.Fatalf("stale list read brought deleted list back: %+v", m.displayedLists)
	}
	if !listShown(m.displayedLists, "UL_2") {
		t.Fatalf("remaining list missing: %+v", m.displayedLists)
	}

	onlyAlpha := []domain.StarList{{ID: "UL_2", Name: "Alpha", RepoCount: 1}}
	m = updateWithMsg(m, listsLoadedMsg{lists: onlyAlpha, gen: m.listsGen})
	if len(m.hiddenLists) != 0 {
		t.Fatalf("list tombstone survived an absent read: %v", m.hiddenLists)
	}
	m = updateWithMsg(m, listsLoadedMsg{lists: svc.lists, gen: m.listsGen})
	if !listShown(m.displayedLists, "UL_1") {
		t.Fatalf("re-added list stayed hidden after clearing: %+v", m.displayedLists)
	}
}

// TestDeletedListHiddenAtMostThirtySeconds: the 30s cap also applies to a
// deleted list.
func TestDeletedListHiddenAtMostThirtySeconds(t *testing.T) {
	t.Parallel()
	now := fixedTestNow()
	svc := &recordingFakeService{lists: []domain.StarList{
		{ID: "UL_1", Name: "zeta", RepoCount: 1},
		{ID: "UL_2", Name: "Alpha", RepoCount: 1},
	}}
	m := newLoadedModelWithClock(t, svc, func() time.Time { return now })
	m.width, m.height = 120, 30
	m = updateWithMsg(m, ctrlKey('d'))
	next, cmd := m.Update(keyPress('y'))
	m = next.(model)
	done, ok := findMutationDone(executeBatch(cmd))
	if !ok || done.err != nil {
		t.Fatalf("delete result = %+v ok=%v", done, ok)
	}
	m = updateWithMsg(m, done)

	now = now.Add(30 * time.Second)
	m = updateWithMsg(m, listsLoadedMsg{lists: svc.lists, gen: m.listsGen})
	if !listShown(m.displayedLists, "UL_1") {
		t.Fatalf("deleted list still hidden at 30s: %+v", m.displayedLists)
	}
}

// TestRefreshShowsRemovedAfterWindow: once 30 seconds pass, ctrl+r shows what
// GitHub says even if its read still carries the old state.
func TestRefreshShowsRemovedAfterWindow(t *testing.T) {
	t.Parallel()
	now := fixedTestNow()
	svcRepos := []domain.Repository{
		{ID: "R_1", NameWithOwner: "owner/one"},
		{ID: "R_2", NameWithOwner: "owner/two"},
	}
	m, svc := repoRemovalFixture(t, &now, svcRepos)
	m = updateWithMsg(m, ctrlKey('d'))
	next, cmd := m.Update(keyPress('y'))
	m = next.(model)
	done, ok := findMutationDone(executeBatch(cmd))
	if !ok || done.err != nil {
		t.Fatalf("mutation result = %+v ok=%v", done, ok)
	}
	m = updateWithMsg(m, done)

	now = now.Add(31 * time.Second)
	m = updateWithMsg(m, ctrlKey('r'))
	if len(m.hiddenRepos) != 0 {
		t.Fatalf("refresh after 30s kept hidden repos: %v", m.hiddenRepos)
	}
	m = updateWithMsg(m, listsLoadedMsg{lists: svc.lists, gen: m.listsGen})
	m = updateWithMsg(m, reposLoadedMsg{
		repos: svc.repos, listID: "UL_1", gen: m.preloader.generation,
	})
	if !repoShown(m.displayedRepos, "owner/one") {
		t.Fatalf("ctrl+r after 30s did not show GitHub state: %+v", m.displayedRepos)
	}
}
