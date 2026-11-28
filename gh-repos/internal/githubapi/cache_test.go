package githubapi

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
)

type fakeInnerService struct {
	mu          sync.Mutex
	repos       []domain.RepoRow
	details     map[string]domain.RepoDetail
	listCalls   int
	detailCalls int
	deleteCalls int
}

func (f *fakeInnerService) ListRepos(_ context.Context) ([]domain.RepoRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.listCalls++
	out := make([]domain.RepoRow, len(f.repos))
	copy(out, f.repos)
	return out, nil
}

func (f *fakeInnerService) GetRepoDetail(
	_ context.Context,
	owner, name string,
) (domain.RepoDetail, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.detailCalls++
	return f.details[owner+"/"+name], nil
}

func (f *fakeInnerService) DeleteRepo(_ context.Context, _, _ string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deleteCalls++
	return nil
}

func TestCacheServiceTTLAndInvalidation(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 11, 24, 12, 0, 0, 0, time.UTC)
	inner := &fakeInnerService{
		repos: []domain.RepoRow{{Owner: "alice", Name: "alpha", FullName: "alice/alpha"}},
		details: map[string]domain.RepoDetail{
			"alice/alpha": {FullName: "alice/alpha", ReadmeName: "README.md", ReadmeContent: "hi"},
		},
	}

	svc := NewCacheServiceWithOptions(inner, CacheOptions{
		TTL: 5 * time.Minute,
		Now: func() time.Time { return now },
	})

	if _, err := svc.ListRepos(context.Background()); err != nil {
		t.Fatalf("first ListRepos error: %v", err)
	}
	if _, err := svc.ListRepos(context.Background()); err != nil {
		t.Fatalf("second ListRepos error: %v", err)
	}
	if inner.listCalls != 1 {
		t.Fatalf("listCalls = %d, want 1", inner.listCalls)
	}

	if _, err := svc.GetRepoDetail(context.Background(), "alice", "alpha"); err != nil {
		t.Fatalf("first GetRepoDetail error: %v", err)
	}
	if _, err := svc.GetRepoDetail(context.Background(), "alice", "alpha"); err != nil {
		t.Fatalf("second GetRepoDetail error: %v", err)
	}
	if inner.detailCalls != 1 {
		t.Fatalf("detailCalls = %d, want 1", inner.detailCalls)
	}

	if err := svc.DeleteRepo(context.Background(), "alice", "alpha"); err != nil {
		t.Fatalf("DeleteRepo error: %v", err)
	}
	if _, err := svc.ListRepos(context.Background()); err != nil {
		t.Fatalf("ListRepos after delete error: %v", err)
	}
	if _, err := svc.GetRepoDetail(context.Background(), "alice", "alpha"); err != nil {
		t.Fatalf("GetRepoDetail after delete error: %v", err)
	}
	if inner.listCalls != 2 || inner.detailCalls != 2 {
		t.Fatalf("calls after delete = (%d, %d), want (2, 2)", inner.listCalls, inner.detailCalls)
	}

	now = now.Add(6 * time.Minute)
	if _, err := svc.ListRepos(context.Background()); err != nil {
		t.Fatalf("ListRepos after TTL error: %v", err)
	}
	if inner.listCalls != 3 {
		t.Fatalf("listCalls after TTL = %d, want 3", inner.listCalls)
	}

	svc.(interface{ Invalidate() }).Invalidate()
	if _, err := svc.ListRepos(context.Background()); err != nil {
		t.Fatalf("ListRepos after Invalidate error: %v", err)
	}
	if inner.listCalls != 4 {
		t.Fatalf("listCalls after Invalidate = %d, want 4", inner.listCalls)
	}
}
