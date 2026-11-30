package githubapi

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
)

// fakeCacheInner implements Service with canned responses. Its list methods
// honor domain.ListOptions.Limit like the production GraphQL pager does.
type fakeCacheInner struct {
	listCalls    int
	reposCalls   map[string]int
	starredCalls int
	lists        []domain.StarList
	repos        map[string][]domain.Repository
	starred      []domain.Repository
	listErr      error
	reposErr     error
}

func (f *fakeCacheInner) ListStarLists(
	_ context.Context,
	options ...domain.ListOptions,
) ([]domain.StarList, error) {
	f.listCalls++
	lists := f.lists
	if limit := limitFromOptions(options); limit > 0 && len(lists) > limit {
		lists = lists[:limit]
	}
	return lists, f.listErr
}

func (f *fakeCacheInner) ListRepositories(
	_ context.Context,
	listID string,
	options ...domain.ListOptions,
) ([]domain.Repository, error) {
	if f.reposCalls == nil {
		f.reposCalls = make(map[string]int)
	}
	f.reposCalls[listID]++
	if f.reposErr != nil {
		return nil, f.reposErr
	}
	repos := f.repos[listID]
	if limit := limitFromOptions(options); limit > 0 && len(repos) > limit {
		repos = repos[:limit]
	}
	return repos, nil
}

func (f *fakeCacheInner) ListStarredRepositories(
	_ context.Context,
	options ...domain.ListOptions,
) ([]domain.Repository, error) {
	f.starredCalls++
	starred := f.starred
	if limit := limitFromOptions(options); limit > 0 && len(starred) > limit {
		starred = starred[:limit]
	}
	return starred, nil
}

func (f *fakeCacheInner) GetRepositoryMemberships(
	context.Context,
	string,
) (string, []string, error) {
	return "R_1", nil, nil
}

func (f *fakeCacheInner) DeleteStarList(context.Context, string) error {
	return nil
}

func (f *fakeCacheInner) UpdateRepositoryLists(context.Context, string, []string) error {
	return nil
}

func TestCacheServiceHits(t *testing.T) {
	inner := &fakeCacheInner{
		lists: []domain.StarList{
			{Name: "test", ID: "UL_1", URL: "https://github.com/stars/testuser/lists/test"},
		},
		repos: map[string][]domain.Repository{
			"UL_1": {{NameWithOwner: "owner/repo"}},
		},
	}
	svc := newCacheService(inner)
	// Use a long TTL so cache doesn't expire during test.
	svc.ttl = 10 * time.Minute

	ctx := context.Background()

	// First call - should hit inner.
	lists1, err := svc.ListStarLists(ctx)
	if err != nil {
		t.Fatalf("first ListStarLists: %v", err)
	}
	if len(lists1) != 1 {
		t.Fatalf("first call got %d lists, want 1", len(lists1))
	}
	if inner.listCalls != 1 {
		t.Fatalf("inner calls = %d, want 1", inner.listCalls)
	}

	// A cache hit must serve the first-seen value even after the inner
	// data changes; only a refetch may observe the new value.
	inner.lists = []domain.StarList{{Name: "changed", ID: "UL_9"}}

	// Second call - should be cached.
	lists2, err := svc.ListStarLists(ctx)
	if err != nil {
		t.Fatalf("second ListStarLists: %v", err)
	}
	if len(lists2) != 1 || lists2[0].Name != "test" {
		t.Fatalf("second call got %+v, want the cached first value", lists2)
	}
	if inner.listCalls != 1 {
		t.Fatalf("inner calls after cache = %d, want 1 (should not increase)", inner.listCalls)
	}

	// Repos: first call hits inner.
	repos1, err := svc.ListRepositories(ctx, "UL_1")
	if err != nil {
		t.Fatalf("first ListRepositories: %v", err)
	}
	if len(repos1) != 1 {
		t.Fatalf("first repos call got %d, want 1", len(repos1))
	}
	if inner.reposCalls["UL_1"] != 1 {
		t.Fatalf("inner repos calls = %d, want 1", inner.reposCalls["UL_1"])
	}

	inner.repos["UL_1"] = []domain.Repository{{NameWithOwner: "owner/changed"}}

	// Second repos call - should be cached.
	repos2, err := svc.ListRepositories(ctx, "UL_1")
	if err != nil {
		t.Fatalf("second ListRepositories: %v", err)
	}
	if len(repos2) != 1 || repos2[0].NameWithOwner != "owner/repo" {
		t.Fatalf("second repos call got %+v, want the cached first value", repos2)
	}
	if inner.reposCalls["UL_1"] != 1 {
		t.Fatalf(
			"inner repos calls after cache = %d, want 1 (should not increase)",
			inner.reposCalls["UL_1"],
		)
	}
}

func TestCacheServiceLimitedResultsNotCached(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("ListStarLists", func(t *testing.T) {
		t.Parallel()
		inner := &fakeCacheInner{lists: []domain.StarList{
			{Name: "one", ID: "UL_1"},
			{Name: "two", ID: "UL_2"},
			{Name: "three", ID: "UL_3"},
		}}
		svc := newCacheService(inner)
		svc.ttl = 10 * time.Minute

		lists, err := svc.ListStarLists(ctx, domain.ListOptions{Limit: 1})
		if err != nil {
			t.Fatalf("limited ListStarLists: %v", err)
		}
		if len(lists) != 1 {
			t.Fatalf("limited call got %d lists, want 1", len(lists))
		}
		if inner.listCalls != 1 {
			t.Fatalf("inner calls after limited call = %d, want 1", inner.listCalls)
		}

		lists, err = svc.ListStarLists(ctx)
		if err != nil {
			t.Fatalf("unlimited ListStarLists: %v", err)
		}
		if len(lists) != 3 {
			t.Fatalf("unlimited call got %d lists, want 3 (limited result was cached)", len(lists))
		}
		if inner.listCalls != 2 {
			t.Fatalf("inner calls after unlimited call = %d, want 2", inner.listCalls)
		}

		lists, err = svc.ListStarLists(ctx, domain.ListOptions{Limit: 2})
		if err != nil {
			t.Fatalf("second limited ListStarLists: %v", err)
		}
		if len(lists) != 2 {
			t.Fatalf("limited call after full fetch got %d lists, want 2", len(lists))
		}
		if inner.listCalls != 2 {
			t.Fatalf("inner calls after second limited call = %d, want 2 (should hit cache)",
				inner.listCalls)
		}
	})

	t.Run("ListRepositories", func(t *testing.T) {
		t.Parallel()
		inner := &fakeCacheInner{repos: map[string][]domain.Repository{
			"UL_1": {
				{NameWithOwner: "owner/one"},
				{NameWithOwner: "owner/two"},
				{NameWithOwner: "owner/three"},
			},
		}}
		svc := newCacheService(inner)
		svc.ttl = 10 * time.Minute

		repos, err := svc.ListRepositories(ctx, "UL_1", domain.ListOptions{Limit: 1})
		if err != nil {
			t.Fatalf("limited ListRepositories: %v", err)
		}
		if len(repos) != 1 {
			t.Fatalf("limited call got %d repos, want 1", len(repos))
		}
		if inner.reposCalls["UL_1"] != 1 {
			t.Fatalf("inner calls after limited call = %d, want 1", inner.reposCalls["UL_1"])
		}

		repos, err = svc.ListRepositories(ctx, "UL_1")
		if err != nil {
			t.Fatalf("unlimited ListRepositories: %v", err)
		}
		if len(repos) != 3 {
			t.Fatalf("unlimited call got %d repos, want 3 (limited result was cached)", len(repos))
		}
		if inner.reposCalls["UL_1"] != 2 {
			t.Fatalf("inner calls after unlimited call = %d, want 2", inner.reposCalls["UL_1"])
		}

		repos, err = svc.ListRepositories(ctx, "UL_1", domain.ListOptions{Limit: 2})
		if err != nil {
			t.Fatalf("second limited ListRepositories: %v", err)
		}
		if len(repos) != 2 {
			t.Fatalf("limited call after full fetch got %d repos, want 2", len(repos))
		}
		if inner.reposCalls["UL_1"] != 2 {
			t.Fatalf("inner calls after second limited call = %d, want 2 (should hit cache)",
				inner.reposCalls["UL_1"])
		}
	})

	t.Run("ListStarredRepositories", func(t *testing.T) {
		t.Parallel()
		inner := &fakeCacheInner{starred: []domain.Repository{
			{NameWithOwner: "owner/one"},
			{NameWithOwner: "owner/two"},
			{NameWithOwner: "owner/three"},
		}}
		svc := newCacheService(inner)
		svc.ttl = 10 * time.Minute

		repos, err := svc.ListStarredRepositories(ctx, domain.ListOptions{Limit: 1})
		if err != nil {
			t.Fatalf("limited ListStarredRepositories: %v", err)
		}
		if len(repos) != 1 {
			t.Fatalf("limited call got %d repos, want 1", len(repos))
		}
		if inner.starredCalls != 1 {
			t.Fatalf("inner calls after limited call = %d, want 1", inner.starredCalls)
		}

		repos, err = svc.ListStarredRepositories(ctx)
		if err != nil {
			t.Fatalf("unlimited ListStarredRepositories: %v", err)
		}
		if len(repos) != 3 {
			t.Fatalf("unlimited call got %d repos, want 3 (limited result was cached)", len(repos))
		}
		if inner.starredCalls != 2 {
			t.Fatalf("inner calls after unlimited call = %d, want 2", inner.starredCalls)
		}

		repos, err = svc.ListStarredRepositories(ctx, domain.ListOptions{Limit: 2})
		if err != nil {
			t.Fatalf("second limited ListStarredRepositories: %v", err)
		}
		if len(repos) != 2 {
			t.Fatalf("limited call after full fetch got %d repos, want 2", len(repos))
		}
		if inner.starredCalls != 2 {
			t.Fatalf("inner calls after second limited call = %d, want 2 (should hit cache)",
				inner.starredCalls)
		}
	})
}

func TestCacheServiceMisses(t *testing.T) {
	inner := &fakeCacheInner{
		lists: []domain.StarList{
			{Name: "test", ID: "UL_1", URL: "https://github.com/stars/testuser/lists/test"},
		},
	}
	svc := newCacheService(inner)

	ctx := context.Background()

	// First call fills cache.
	_, err := svc.ListStarLists(ctx)
	if err != nil {
		t.Fatalf("first call: %v", err)
	}

	// Expire the entry in place: deterministic, no wall-clock sleep.
	svc.mu.Lock()
	svc.listsEntry.expiry = time.Now().Add(-time.Second)
	svc.mu.Unlock()

	// Second call should re-fetch.
	_, err = svc.ListStarLists(ctx)
	if err != nil {
		t.Fatalf("second call: %v", err)
	}
	if inner.listCalls != 2 {
		t.Fatalf("inner calls after expired TTL = %d, want 2", inner.listCalls)
	}
}

func TestCacheServicePerListID(t *testing.T) {
	inner := &fakeCacheInner{
		repos: map[string][]domain.Repository{
			"UL_1": {{NameWithOwner: "owner/one"}},
			"UL_2": {{NameWithOwner: "owner/two"}},
		},
	}
	svc := newCacheService(inner)
	svc.ttl = 10 * time.Minute

	ctx := context.Background()

	// Fetch UL_1.
	_, err := svc.ListRepositories(ctx, "UL_1")
	if err != nil {
		t.Fatalf("UL_1 fetch: %v", err)
	}

	// Fetch UL_2 - should miss cache (different key).
	_, err = svc.ListRepositories(ctx, "UL_2")
	if err != nil {
		t.Fatalf("UL_2 fetch: %v", err)
	}

	if inner.reposCalls["UL_1"] != 1 {
		t.Fatalf("UL_1 calls = %d, want 1", inner.reposCalls["UL_1"])
	}
	if inner.reposCalls["UL_2"] != 1 {
		t.Fatalf("UL_2 calls = %d, want 1", inner.reposCalls["UL_2"])
	}

	// Fetch UL_1 again - should be cached.
	inner.repos["UL_1"] = []domain.Repository{{NameWithOwner: "owner/changed"}}
	reposAgain, err := svc.ListRepositories(ctx, "UL_1")
	if err != nil {
		t.Fatalf("UL_1 re-fetch: %v", err)
	}
	if len(reposAgain) != 1 || reposAgain[0].NameWithOwner != "owner/one" {
		t.Fatalf("UL_1 re-fetch got %+v, want the cached first value", reposAgain)
	}
	if inner.reposCalls["UL_1"] != 1 {
		t.Fatalf(
			"UL_1 calls after cache = %d, want 1 (should not increase)",
			inner.reposCalls["UL_1"],
		)
	}
}

func TestCacheServiceListStarredRepositoriesCaches(t *testing.T) {
	inner := &fakeCacheInner{
		starred: []domain.Repository{{NameWithOwner: "owner/starred"}},
	}
	svc := newCacheService(inner)
	svc.ttl = 10 * time.Minute

	ctx := context.Background()

	// First call hits inner.
	repos1, err := svc.ListStarredRepositories(ctx)
	if err != nil {
		t.Fatalf("first ListStarredRepositories: %v", err)
	}
	if len(repos1) != 1 {
		t.Fatalf("first call got %d repos, want 1", len(repos1))
	}
	if inner.starredCalls != 1 {
		t.Fatalf("inner starred calls = %d, want 1", inner.starredCalls)
	}

	// A cache hit must serve the first-seen value even after the inner
	// data changes.
	inner.starred = []domain.Repository{{NameWithOwner: "owner/changed"}}

	// Second call is cached.
	repos2, err := svc.ListStarredRepositories(ctx)
	if err != nil {
		t.Fatalf("second ListStarredRepositories: %v", err)
	}
	if len(repos2) != 1 || repos2[0].NameWithOwner != "owner/starred" {
		t.Fatalf("second call got %+v, want the cached first value", repos2)
	}
	if inner.starredCalls != 1 {
		t.Fatalf(
			"inner starred calls after cache = %d, want 1 (should not increase)",
			inner.starredCalls,
		)
	}
}

func TestCacheServiceErrorPropagation(t *testing.T) {
	inner := &fakeCacheInner{
		listErr: errors.New("network error"),
	}
	svc := newCacheService(inner)

	_, err := svc.ListStarLists(context.Background())
	if err == nil || err.Error() != "network error" {
		t.Fatalf("got error %v, want 'network error'", err)
	}
	// Error should NOT be cached.
	_, err = svc.ListStarLists(context.Background())
	if err == nil || err.Error() != "network error" {
		t.Fatalf("second call got error %v, want 'network error'", err)
	}
	if inner.listCalls != 2 {
		t.Fatalf(
			"inner calls after error = %d, want 2 (errors should not be cached)",
			inner.listCalls,
		)
	}
}

func TestCacheServiceUpdateRepositoryListsInvalidates(t *testing.T) {
	inner := &fakeCacheInner{
		lists: []domain.StarList{{Name: "test", ID: "UL_1"}},
		repos: map[string][]domain.Repository{
			"UL_1": {{ID: "R_1", NameWithOwner: "owner/stale"}},
		},
	}
	svc := newCacheService(inner)
	svc.ttl = 10 * time.Minute

	ctx := context.Background()
	if _, err := svc.ListStarLists(ctx); err != nil {
		t.Fatalf("first ListStarLists: %v", err)
	}
	if _, err := svc.ListRepositories(ctx, "UL_1"); err != nil {
		t.Fatalf("first ListRepositories: %v", err)
	}

	inner.repos["UL_1"] = []domain.Repository{{ID: "R_1", NameWithOwner: "owner/fresh"}}
	if err := svc.UpdateRepositoryLists(ctx, "R_1", nil); err != nil {
		t.Fatalf("UpdateRepositoryLists: %v", err)
	}

	if _, err := svc.ListStarLists(ctx); err != nil {
		t.Fatalf("post-invalidate ListStarLists: %v", err)
	}
	repos, err := svc.ListRepositories(ctx, "UL_1")
	if err != nil {
		t.Fatalf("post-invalidate ListRepositories: %v", err)
	}
	if inner.listCalls != 2 {
		t.Fatalf("list calls after invalidation = %d, want 2", inner.listCalls)
	}
	if len(repos) != 1 || repos[0].NameWithOwner != "owner/fresh" {
		t.Fatalf("ListRepositories after invalidation = %+v, want owner/fresh", repos)
	}
}

func TestCacheHitsReturnCallerOwnedSlices(t *testing.T) {
	t.Parallel()
	inner := &fakeCacheInner{
		lists: []domain.StarList{{ID: "UL_1", Name: "one"}, {ID: "UL_2", Name: "two"}},
		repos: map[string][]domain.Repository{
			"UL_1": {{NameWithOwner: "a/1"}, {NameWithOwner: "a/2"}},
		},
		starred: []domain.Repository{{NameWithOwner: "s/1"}, {NameWithOwner: "s/2"}},
	}
	svc := newCacheService(inner)
	svc.ttl = 10 * time.Minute
	ctx := context.Background()
	tests := []struct {
		name string
		read func() (string, func())
		want string
	}{
		{"ListStarLists", func() (string, func()) {
			got, _ := svc.ListStarLists(ctx)
			return got[0].ID, func() { got[0], got[1] = got[1], got[0] }
		}, "UL_1"},
		{"ListRepositories", func() (string, func()) {
			got, _ := svc.ListRepositories(ctx, "UL_1")
			return got[0].NameWithOwner, func() { got[0], got[1] = got[1], got[0] }
		}, "a/1"},
		{"ListStarredRepositories", func() (string, func()) {
			got, _ := svc.ListStarredRepositories(ctx)
			return got[0].NameWithOwner, func() { got[0], got[1] = got[1], got[0] }
		}, "s/1"},
	}
	for _, tt := range tests {
		_, mutate := tt.read() // fill the cache, then reorder the returned slice
		mutate()
		if first, _ := tt.read(); first != tt.want {
			t.Errorf(
				"%s: cache hit starts with %q after caller reorder, want %q",
				tt.name,
				first,
				tt.want,
			)
		}
	}
}
