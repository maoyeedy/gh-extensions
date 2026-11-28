package githubapi

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/cli/go-gh/v2/pkg/api"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
)

type retryFakeService struct {
	listErrs  []error
	listCalls int
}

func (f *retryFakeService) ListRepos(_ context.Context) ([]domain.RepoRow, error) {
	f.listCalls++
	if len(f.listErrs) > 0 {
		err := f.listErrs[0]
		f.listErrs = f.listErrs[1:]
		if err != nil {
			return nil, err
		}
	}
	return []domain.RepoRow{{FullName: "alice/ok"}}, nil
}

func (f *retryFakeService) GetRepoDetail(
	_ context.Context,
	_, _ string,
) (domain.RepoDetail, error) {
	return domain.RepoDetail{}, nil
}

func TestRetryServiceRetriesTransientOnly(t *testing.T) {
	t.Parallel()

	inner := &retryFakeService{
		listErrs: []error{
			&api.HTTPError{StatusCode: http.StatusInternalServerError},
			&api.HTTPError{StatusCode: http.StatusTooManyRequests},
			nil,
		},
	}

	svc := NewRetryService(inner, 3, time.Millisecond)
	svc.sleep = func(_ context.Context, _ time.Duration) error { return nil }

	repos, err := svc.ListRepos(context.Background())
	if err != nil {
		t.Fatalf("ListRepos error: %v", err)
	}
	if len(repos) != 1 || inner.listCalls != 3 {
		t.Fatalf("got %d repos in %d calls, want 1 repo in 3 calls", len(repos), inner.listCalls)
	}

	nonTransient := &retryFakeService{
		listErrs: []error{errors.New("permanent failure")},
	}
	svc2 := NewRetryService(nonTransient, 3, time.Millisecond)
	svc2.sleep = func(_ context.Context, _ time.Duration) error { return nil }
	if _, err := svc2.ListRepos(context.Background()); err == nil {
		t.Fatal("expected non-transient error")
	}
	if nonTransient.listCalls != 1 {
		t.Fatalf("non-transient listCalls = %d, want 1", nonTransient.listCalls)
	}
}
