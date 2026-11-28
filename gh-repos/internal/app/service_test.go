package app

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
)

type fakeAppService struct {
	mu          sync.Mutex
	deleted     []string
	deleteErrs  map[string]error
	invalidated int
}

func (f *fakeAppService) ListRepos(_ context.Context) ([]domain.RepoRow, error) {
	return nil, nil
}

func (f *fakeAppService) GetRepoDetail(
	_ context.Context,
	_, _ string,
) (domain.RepoDetail, error) {
	return domain.RepoDetail{}, nil
}

func (f *fakeAppService) DeleteRepo(_ context.Context, owner, name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	full := owner + "/" + name
	if err, ok := f.deleteErrs[full]; ok {
		return err
	}
	f.deleted = append(f.deleted, full)
	return nil
}

func (f *fakeAppService) Invalidate() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.invalidated++
}

func TestRepoServiceDeleteReposPartialFailure(t *testing.T) {
	t.Parallel()

	boom := errors.New("forbidden")
	fake := &fakeAppService{
		deleteErrs: map[string]error{
			"alice/two": boom,
		},
	}
	svc := NewRepoService(fake)

	repos := []domain.RepoRow{
		{Owner: "alice", Name: "one", FullName: "alice/one"},
		{Owner: "alice", Name: "two", FullName: "alice/two"},
		{Owner: "alice", Name: "three", FullName: "alice/three"},
	}

	res := svc.DeleteRepos(context.Background(), repos)
	slices.Sort(res.Succeeded)

	wantSucceeded := []string{"alice/one", "alice/three"}
	if !slices.Equal(res.Succeeded, wantSucceeded) {
		t.Fatalf("Succeeded = %v, want %v", res.Succeeded, wantSucceeded)
	}
	if !errors.Is(res.Failed["alice/two"], boom) || len(res.Failed) != 1 {
		t.Fatalf("Failed = %v, want only alice/two=%v", res.Failed, boom)
	}

	svc.Invalidate()
	if fake.invalidated != 1 {
		t.Fatalf("invalidated = %d, want 1", fake.invalidated)
	}
}
