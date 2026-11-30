package tui

import (
	"context"
	"strings"
	"sync"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
	"github.com/maoyeedy/gh-extensions/gh-stars/internal/githubapi"
)

func TestPreloaderRespectsConcurrencyCap(t *testing.T) {
	t.Parallel()
	svc := fiveListsSvc()
	m := newTestModel(svc)

	next, _ := m.Update(listsLoadedMsg{lists: svc.lists})
	m = next.(model)

	// At most 3 loads should be in flight.
	if m.preloader.inFlight() > 3 {
		t.Errorf("preloadInFlight = %d after listsLoadedMsg, want <= 3", m.preloader.inFlight())
	}
	if m.preloader.inFlight() != 3 {
		t.Errorf("preloadInFlight = %d, want exactly 3 (cap not filled)", m.preloader.inFlight())
	}
	if len(m.preloader.queue) != 3 {
		t.Errorf(
			"preloadQueue len = %d, want 3 (remaining real lists + Unlisted)",
			len(m.preloader.queue),
		)
	}

	// Deliver one success -- a 4th load should now be scheduled.
	inflight := m.preloader.inFlight()
	next2, _ := m.Update(
		reposLoadedMsg{repos: svc.repos, listID: svc.lists[0].ID, gen: m.preloader.generation},
	)
	m2 := next2.(model)

	// preloadInFlight should have decreased by 1 then increased by 1 (net same or +0).
	// It decreased when the response arrived, and then schedulePreload added the next one.
	// Since there are 2 in the queue, one is scheduled: inflight stays the same.
	if m2.preloader.inFlight() != inflight {
		t.Errorf(
			"preloadInFlight = %d after one reposLoadedMsg, want %d (one freed, one scheduled)",
			m2.preloader.inFlight(), inflight,
		)
	}
	// Queue should have shrunk by 1 (one was promoted to in-flight).
	if len(m2.preloader.queue) != 2 {
		t.Errorf("preloadQueue len = %d after one response, want 2", len(m2.preloader.queue))
	}
}

func TestFocusedLoadPriority(t *testing.T) {
	t.Parallel()

	// Test enqueueFront directly (core focus promotion logic).
	p := newPreloader()
	p.queue = []string{"UL_4", "UL_5"}
	p.enqueueFront("UL_3")
	want := []string{"UL_3", "UL_4", "UL_5"}
	for i, id := range want {
		if p.queue[i] != id {
			t.Errorf("after enqueueFront(UL_3): queue[%d] = %s, want %s", i, p.queue[i], id)
		}
	}

	// Dedup: enqueueFront removes existing occurrence.
	p.enqueueFront("UL_4")
	want2 := []string{"UL_4", "UL_3", "UL_5"}
	for i, id := range want2 {
		if p.queue[i] != id {
			t.Errorf("after enqueueFront(UL_4) dedup: queue[%d] = %s, want %s", i, p.queue[i], id)
		}
	}

	// Through focusList: verify an idle list gets promoted to front of queue.
	m := newLoadedModel(t, fiveListsSvc())

	// Reset: 3 preload slots held by other lists, empty cache, a queue that
	// does not contain UL_4.
	m.preloader.cache = make(map[string]*repoCacheEntry)
	m.preloader.queue = []string{"UL_5", "UL_3"}
	cancelled := map[string]bool{}
	m.preloader.preloadCancels = map[string]context.CancelFunc{}
	for _, id := range []string{"UL_X", "UL_Y", "UL_Z"} {
		m.preloader.preloadCancels[id] = func() { cancelled[id] = true }
	}

	// Focus UL_4 (idle): the other preloads are cancelled to free their slots
	// and UL_4 is the first load started.
	_ = m.focusList(4)

	if len(cancelled) != 3 {
		t.Errorf("cancelled = %v, want UL_X, UL_Y, UL_Z", cancelled)
	}
	if e := m.preloader.cache["UL_4"]; e == nil || e.state != repoCacheLoading {
		t.Errorf("cache[UL_4] = %+v, want loading", e)
	}
	if _, ok := m.preloader.preloadCancels["UL_4"]; !ok {
		t.Errorf("preloadCancels = %v, want UL_4 holding a slot", m.preloader.preloadCancels)
	}
}

func TestPreviewKeyOpensRepoDetailModal(t *testing.T) {
	t.Parallel()
	m := newLoadedModelWithRepos(t, threeListsSvc())
	m.activePane = paneDetail
	m.focusedList = &m.lists[0]

	m2 := updateWithMsg(m, keyPress('p'))

	if m2.modal == nil {
		t.Fatal("modal should be non-nil after 'p' in repo pane")
	}
	if m2.modal.kind != modalRepoDetail {
		t.Errorf("modal kind = %d, want modalRepoDetail", m2.modal.kind)
	}
}

func TestPreviewKeyOpensListDetailModal(t *testing.T) {
	t.Parallel()
	m := newLoadedModel(t, threeListsSvc())
	m.activePane = paneList

	m2 := updateWithMsg(m, keyPress('p'))
	if m2.modal == nil {
		t.Fatal("modal should be non-nil after 'p' in list pane")
	}
	if m2.modal.kind != modalListDetail {
		t.Errorf("modal kind = %d, want modalListDetail", m2.modal.kind)
	}
	if m2.modal.list.ID == "" {
		t.Error("modal list should be populated from displayed lists")
	}
}

func TestListDetailPrivacyBadge(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	publicList := svc.lists[0]
	publicList.IsPrivate = false
	privateList := svc.lists[1]
	privateList.IsPrivate = true

	publicView := newListDetailModal(publicList).viewListDetail(fixedTestNow())
	privateView := newListDetailModal(privateList).viewListDetail(fixedTestNow())

	if !strings.Contains(publicView, "public") {
		t.Fatalf("public list detail should include public badge; view = %q", publicView)
	}
	if !strings.Contains(privateView, "private") {
		t.Fatalf("private list detail should include private badge; view = %q", privateView)
	}
	if strings.Contains(publicView, "private") {
		t.Fatalf("public list detail should not include private badge; view = %q", publicView)
	}
	if strings.Contains(privateView, "public") {
		t.Fatalf("private list detail should not include public badge; view = %q", privateView)
	}
}

func TestUnlistedVirtualEntry(t *testing.T) {
	t.Parallel()
	m := newLoadedModel(t, threeListsSvc())

	if len(m.displayedLists) == 0 || m.displayedLists[0].Name != "Unlisted" {
		t.Fatalf("first displayed list = %+v, want Unlisted virtual entry", m.displayedLists)
	}
	counts := map[string]int{}
	for _, list := range m.displayedLists {
		counts[list.Name]++
	}
	if counts["Unlisted"] != 1 {
		t.Fatalf("Unlisted count = %d, want 1", counts["Unlisted"])
	}
	if counts["All Starred"] != 0 {
		t.Fatalf("All Starred should not be present; displayedLists = %+v", m.displayedLists)
	}

	m.activePane = paneList
	m.listCursor = 0
	next := updateWithMsg(m, ctrlKey('d'))
	if next.modal != nil {
		t.Fatalf("ctrl+d opened modal for virtual list")
	}
	if !strings.Contains(next.statusMsg, "virtual list") {
		t.Fatalf("ctrl+d statusMsg = %q, want virtual-list explanation", next.statusMsg)
	}
}

func TestUnlistedVirtualEntryLoadsThroughRepoCache(t *testing.T) {
	t.Parallel()
	svc := &fakeService{
		lists: []domain.StarList{{ID: "UL_1", Name: "Go"}},
		repos: []domain.Repository{
			{ID: "R_listed", NameWithOwner: "owner/listed"},
		},
		starred: []domain.Repository{
			{ID: "R_listed", NameWithOwner: "owner/listed"},
			{ID: "R_unlisted", NameWithOwner: "owner/unlisted"},
		},
	}
	m := newLoadedModel(t, svc)

	cmd := m.focusList(0)
	if cmd == nil {
		t.Fatal("focusList(Unlisted) should schedule a repo-cache load")
	}
	entry := m.preloader.cache[virtualUnlistedListID]
	if entry == nil || entry.state != repoCacheLoading {
		t.Fatalf("virtual cache entry = %+v, want loading", entry)
	}

	msg, ok := loadReposCmd(
		context.Background(),
		svc,
		virtualUnlistedListID,
		m.preloader.generation,
	)().(reposLoadedMsg)
	if !ok {
		t.Fatal("loadReposCmd should return reposLoadedMsg")
	}
	m = updateWithMsg(m, msg)
	entry = m.preloader.cache[virtualUnlistedListID]
	if entry == nil || entry.state != repoCacheLoaded {
		t.Fatalf("virtual cache entry after load = %+v, want loaded", entry)
	}
	if len(entry.repos) != 1 || entry.repos[0].NameWithOwner != "owner/unlisted" {
		t.Fatalf("virtual repos = %+v, want only owner/unlisted", entry.repos)
	}
}

type countingRepoService struct {
	fakeService
	mu            sync.Mutex
	reposByList   map[string][]domain.Repository
	listRepoCalls map[string]int
	starredCalls  int
}

func (c *countingRepoService) ListRepositories(
	_ context.Context,
	listID string,
	_ ...domain.ListOptions,
) ([]domain.Repository, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.listRepoCalls == nil {
		c.listRepoCalls = make(map[string]int)
	}
	c.listRepoCalls[listID]++
	return c.reposByList[listID], nil
}

func (c *countingRepoService) ListStarredRepositories(
	_ context.Context,
	_ ...domain.ListOptions,
) ([]domain.Repository, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.starredCalls++
	return c.starred, nil
}

func TestUnlistedBackgroundPreloadZeroDuplicateCalls(t *testing.T) {
	t.Parallel()
	raw := &countingRepoService{
		lists: []domain.StarList{
			{ID: "UL_1", Name: "Go", RepoCount: 1},
			{ID: "UL_2", Name: "Rust", RepoCount: 1},
		},
		starred: []domain.Repository{
			{ID: "R_1", NameWithOwner: "owner/go-repo", StarredAt: "2024-05-01T00:00:00Z"},
			{ID: "R_2", NameWithOwner: "owner/rust-repo", StarredAt: "2024-05-02T00:00:00Z"},
			{ID: "R_3", NameWithOwner: "owner/unlisted-a", StarredAt: "2024-05-03T00:00:00Z"},
		},
		reposByList: map[string][]domain.Repository{
			"UL_1": {{ID: "R_1", NameWithOwner: "owner/go-repo"}},
			"UL_2": {{ID: "R_2", NameWithOwner: "owner/rust-repo"}},
		},
	}
	cached := githubapi.NewCacheService(raw)
	m := newTestModel(cached)

	lists, err := cached.ListStarLists(context.Background())
	if err != nil {
		t.Fatalf("ListStarLists: %v", err)
	}
	next, cmd := m.Update(listsLoadedMsg{lists: lists})
	m = next.(model)

	// Unlisted must not start while real lists are still in flight.
	if e := m.preloader.cache[virtualUnlistedListID]; e != nil {
		t.Fatalf("Unlisted cache entry = %+v while real lists in flight, want nil", e)
	}

	var queue []tea.Msg
	queue = append(queue, executeBatch(cmd)...)

	sawFirstRealDone := false
	sawUnlistedScheduled := false
	for len(queue) > 0 {
		msg := queue[0]
		queue = queue[1:]

		next, nextCmd := m.Update(msg)
		m = next.(model)

		if rl, ok := msg.(reposLoadedMsg); ok && rl.listID != virtualUnlistedListID {
			if !sawFirstRealDone {
				sawFirstRealDone = true
				if e := m.preloader.cache[virtualUnlistedListID]; e != nil {
					t.Fatalf("Unlisted started while another real list still in flight: %+v", e)
				}
			} else if e := m.preloader.cache[virtualUnlistedListID]; e != nil && e.state == repoCacheLoading {
				sawUnlistedScheduled = true
			}
		}
		queue = append(queue, executeBatch(nextCmd)...)
	}

	if !sawUnlistedScheduled {
		t.Fatal("Unlisted was not scheduled automatically after real lists finished")
	}
	if m.anyPending() {
		t.Fatal("anyPending should be false after background preload completes")
	}
	entry := m.preloader.cache[virtualUnlistedListID]
	if entry == nil || entry.state != repoCacheLoaded {
		t.Fatalf("Unlisted cache entry = %+v, want loaded", entry)
	}
	if len(entry.repos) != 1 || entry.repos[0].NameWithOwner != "owner/unlisted-a" {
		t.Fatalf("Unlisted repos = %+v, want [owner/unlisted-a]", entry.repos)
	}

	raw.mu.Lock()
	defer raw.mu.Unlock()
	for _, id := range []string{"UL_1", "UL_2"} {
		if got := raw.listRepoCalls[id]; got != 1 {
			t.Errorf("ListRepositories(%s) calls = %d, want 1 (no duplicate fetches)", id, got)
		}
	}
	if raw.starredCalls != 1 {
		t.Errorf(
			"ListStarredRepositories calls = %d, want 1 (no duplicate fetches)",
			raw.starredCalls,
		)
	}
}
