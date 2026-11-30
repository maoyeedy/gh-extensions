package app

import (
	"context"
	"errors"
	"maps"
	"slices"
	"sync"
	"testing"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
)

type updateCall struct {
	repoID  string
	listIDs []string
}

type fakeAppService struct {
	mu                sync.Mutex
	lists             []domain.StarList
	reposByList       map[string][]domain.Repository
	starred           []domain.Repository
	membershipsByName map[string][]string
	updateCalls       []updateCall
	listErr           error
	listRepoErrByID   map[string]error
	starredErr        error
	updateErrByRepoID map[string]error
}

func (f *fakeAppService) ListStarLists(
	_ context.Context,
	_ ...domain.ListOptions,
) ([]domain.StarList, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.listErr != nil {
		return nil, f.listErr
	}
	return slices.Clone(f.lists), nil
}

func (f *fakeAppService) ListRepositories(
	_ context.Context,
	listID string,
	_ ...domain.ListOptions,
) ([]domain.Repository, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.listRepoErrByID[listID]; err != nil {
		return nil, err
	}
	return slices.Clone(f.reposByList[listID]), nil
}

func (f *fakeAppService) ListStarredRepositories(
	_ context.Context,
	_ ...domain.ListOptions,
) ([]domain.Repository, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.starredErr != nil {
		return nil, f.starredErr
	}
	return slices.Clone(f.starred), nil
}

func (f *fakeAppService) GetRepositoryMemberships(
	_ context.Context,
	nameWithOwner string,
) (string, []string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return "R_" + nameWithOwner, slices.Clone(f.membershipsByName[nameWithOwner]), nil
}

func (f *fakeAppService) DeleteStarList(_ context.Context, _ string) error { return nil }

func (f *fakeAppService) UpdateRepositoryLists(
	_ context.Context,
	repoID string,
	listIDs []string,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.updateErrByRepoID[repoID]; err != nil {
		return err
	}
	f.updateCalls = append(f.updateCalls, updateCall{
		repoID:  repoID,
		listIDs: slices.Clone(listIDs),
	})
	return nil
}

func TestListUnlistedRepos(t *testing.T) {
	t.Parallel()

	t.Run("excludes repositories present in any list", func(t *testing.T) {
		t.Parallel()
		fake := &fakeAppService{
			lists: []domain.StarList{
				{ID: "UL_1", Name: "Tools"},
				{ID: "UL_2", Name: "Libs"},
			},
			reposByList: map[string][]domain.Repository{
				"UL_1": {{ID: "R_1", NameWithOwner: "owner/in-tools"}},
				"UL_2": {{ID: "R_2", NameWithOwner: "owner/in-libs"}},
			},
			starred: []domain.Repository{
				{ID: "R_1", NameWithOwner: "owner/in-tools"},
				{ID: "R_3", NameWithOwner: "owner/unlisted-a"},
				{ID: "R_2", NameWithOwner: "OWNER/IN-LIBS"},
				{ID: "R_4", NameWithOwner: "owner/unlisted-b"},
			},
		}

		got, err := NewStarListService(fake).ListUnlistedRepos(context.Background())
		if err != nil {
			t.Fatalf("ListUnlistedRepos error: %v", err)
		}
		want := []string{"owner/unlisted-a", "owner/unlisted-b"}
		gotNames := make([]string, len(got))
		for i, r := range got {
			gotNames[i] = r.NameWithOwner
		}
		if !slices.Equal(gotNames, want) {
			t.Fatalf("ListUnlistedRepos() = %v, want %v", gotNames, want)
		}
	})

	t.Run("propagates list and starred errors", func(t *testing.T) {
		t.Parallel()
		boom := errors.New("api down")
		if _, err := NewStarListService(&fakeAppService{listErr: boom}).
			ListUnlistedRepos(context.Background()); !errors.Is(err, boom) {
			t.Fatalf("listErr: got %v, want %v", err, boom)
		}
		if _, err := NewStarListService(&fakeAppService{starredErr: boom}).
			ListUnlistedRepos(context.Background()); !errors.Is(err, boom) {
			t.Fatalf("starredErr: got %v, want %v", err, boom)
		}
	})
}

func TestBulkUpdateRepositoryLists(t *testing.T) {
	t.Parallel()

	allLists := []domain.StarList{
		{ID: "UL_a", Name: "A"},
		{ID: "UL_b", Name: "B"},
		{ID: "UL_c", Name: "C"},
	}

	t.Run("adds and removes preserving unrelated memberships", func(t *testing.T) {
		t.Parallel()
		fake := &fakeAppService{
			lists: allLists,
			reposByList: map[string][]domain.Repository{
				"UL_a": {{ID: "R_1", NameWithOwner: "owner/one"}},
				"UL_c": {
					{ID: "R_1", NameWithOwner: "owner/one"},
					{ID: "R_2", NameWithOwner: "owner/two"},
				},
			},
		}
		succeeded, failed, failedNWOs := NewStarListService(fake).BulkUpdateRepositoryLists(
			context.Background(),
			[]string{"owner/one", "owner/two"},
			[]string{"UL_b"},
			[]string{"UL_a"},
		)
		if succeeded != 2 || failed != 0 || len(failedNWOs) != 0 {
			t.Fatalf("result = (%d, %d, %v), want (2, 0, nil)", succeeded, failed, failedNWOs)
		}
		got := make(map[string][]string, len(fake.updateCalls))
		for _, c := range fake.updateCalls {
			got[c.repoID] = c.listIDs
		}
		want := map[string][]string{
			"R_1": {"UL_b", "UL_c"},
			"R_2": {"UL_b", "UL_c"},
		}
		if !maps.EqualFunc(got, want, slices.Equal) {
			t.Fatalf("updateCalls = %v, want %v", got, want)
		}
	})

	t.Run("partial failure isolates failing repo", func(t *testing.T) {
		t.Parallel()
		fake := &fakeAppService{
			lists: allLists,
			reposByList: map[string][]domain.Repository{
				"UL_a": {
					{ID: "R_1", NameWithOwner: "owner/one"},
					{ID: "R_2", NameWithOwner: "owner/two"},
				},
			},
			updateErrByRepoID: map[string]error{"R_2": errors.New("boom")},
		}
		succeeded, failed, failedNWOs := NewStarListService(fake).BulkUpdateRepositoryLists(
			context.Background(),
			[]string{"owner/one", "owner/two"},
			[]string{"UL_b"},
			nil,
		)
		if succeeded != 1 || failed != 1 || !slices.Equal(failedNWOs, []string{"owner/two"}) {
			t.Fatalf(
				"result = (%d, %d, %v), want (1, 1, [owner/two])",
				succeeded,
				failed,
				failedNWOs,
			)
		}
		if len(fake.updateCalls) != 1 || fake.updateCalls[0].repoID != "R_1" {
			t.Fatalf("updateCalls = %+v, want only R_1", fake.updateCalls)
		}
	})

	t.Run("index load failure marks all repos failed", func(t *testing.T) {
		t.Parallel()
		fake := &fakeAppService{
			lists:           allLists,
			listRepoErrByID: map[string]error{"UL_a": errors.New("network down")},
		}
		nwos := []string{"owner/one", "owner/two"}
		succeeded, failed, failedNWOs := NewStarListService(fake).BulkUpdateRepositoryLists(
			context.Background(),
			nwos,
			[]string{"UL_b"},
			nil,
		)
		if succeeded != 0 || failed != 2 || !slices.Equal(failedNWOs, nwos) {
			t.Fatalf("result = (%d, %d, %v), want (0, 2, %v)", succeeded, failed, failedNWOs, nwos)
		}
	})
}

// cachedAppService serves stale reads until Invalidate is called, like the
// production cacheService does within its TTL.
type cachedAppService struct {
	*fakeAppService
	staleLists       []domain.StarList
	staleReposByList map[string][]domain.Repository
	invalidated      bool
}

func (c *cachedAppService) Invalidate() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.invalidated = true
}

func (c *cachedAppService) ListStarLists(
	ctx context.Context,
	opts ...domain.ListOptions,
) ([]domain.StarList, error) {
	c.mu.Lock()
	stale := !c.invalidated
	c.mu.Unlock()
	if stale {
		return slices.Clone(c.staleLists), nil
	}
	return c.fakeAppService.ListStarLists(ctx, opts...)
}

func (c *cachedAppService) ListRepositories(
	ctx context.Context,
	listID string,
	opts ...domain.ListOptions,
) ([]domain.Repository, error) {
	c.mu.Lock()
	stale := !c.invalidated
	c.mu.Unlock()
	if stale {
		return slices.Clone(c.staleReposByList[listID]), nil
	}
	return c.fakeAppService.ListRepositories(ctx, listID, opts...)
}

func TestBulkUpdateWritesMembershipsFromFreshReads(t *testing.T) {
	t.Parallel()
	staleLists := []domain.StarList{{ID: "UL_old", Name: "Old"}, {ID: "UL_go", Name: "Go"}}
	tests := []struct {
		name string
		want []string
	}{
		// R_1 was added to Go and to a brand-new list outside the app after
		// the cache was filled; removing it from Old must keep both.
		{name: "outside additions survive a bulk remove", want: []string{"UL_go", "UL_new"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			svc := &cachedAppService{
				fakeAppService: &fakeAppService{
					lists: append(
						slices.Clone(staleLists),
						domain.StarList{ID: "UL_new", Name: "New"},
					),
					reposByList: map[string][]domain.Repository{
						"UL_old": {{ID: "R_1", NameWithOwner: "owner/one"}},
						"UL_go":  {{ID: "R_1", NameWithOwner: "owner/one"}},
						"UL_new": {{ID: "R_1", NameWithOwner: "owner/one"}},
					},
				},
				staleLists: staleLists,
				staleReposByList: map[string][]domain.Repository{
					"UL_old": {{ID: "R_1", NameWithOwner: "owner/one"}},
				},
			}
			succeeded, failed, _ := NewStarListService(svc).BulkUpdateRepositoryLists(
				context.Background(), []string{"owner/one"}, nil, []string{"UL_old"},
			)
			if succeeded != 1 || failed != 0 {
				t.Fatalf("result = (%d, %d), want (1, 0)", succeeded, failed)
			}
			if len(svc.updateCalls) != 1 || !slices.Equal(svc.updateCalls[0].listIDs, tt.want) {
				t.Fatalf("updateCalls = %v, want R_1 -> %v", svc.updateCalls, tt.want)
			}
		})
	}
}
