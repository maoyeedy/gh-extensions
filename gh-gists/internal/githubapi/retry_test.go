package githubapi

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/cli/go-gh/v2/pkg/api"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
)

type stubService struct {
	listCalls   int
	getCalls    int
	deleteCalls int
	listFn      func() ([]domain.GistRow, error)
	getFn       func(id string) (domain.GistRow, error)
	deleteFn    func(id string) error
}

func (s *stubService) ListGists(_ context.Context) ([]domain.GistRow, error) {
	s.listCalls++
	if s.listFn != nil {
		return s.listFn()
	}
	return nil, nil
}

func (s *stubService) GetGist(_ context.Context, id string) (domain.GistRow, error) {
	s.getCalls++
	if s.getFn != nil {
		return s.getFn(id)
	}
	return domain.GistRow{ID: id}, nil
}

func (s *stubService) DeleteGist(_ context.Context, id string) error {
	s.deleteCalls++
	if s.deleteFn != nil {
		return s.deleteFn(id)
	}
	return nil
}

func TestRetryServiceTransientAndNonTransient(t *testing.T) {
	t.Parallel()

	t.Run("retries 502 then succeeds", func(t *testing.T) {
		t.Parallel()

		inner := &stubService{}
		inner.listFn = func() ([]domain.GistRow, error) {
			if inner.listCalls < 3 {
				return nil, &api.HTTPError{StatusCode: http.StatusBadGateway}
			}
			return []domain.GistRow{{ID: "g1"}}, nil
		}

		var sleeps int
		svc := NewRetryService(inner, 3, time.Millisecond)
		svc.sleep = func(_ context.Context, _ time.Duration) error {
			sleeps++
			return nil
		}

		got, err := svc.ListGists(context.Background())
		if err != nil {
			t.Fatalf("ListGists error: %v", err)
		}
		if len(got) != 1 || inner.listCalls != 3 || sleeps != 2 {
			t.Fatalf("got=%v listCalls=%d sleeps=%d", got, inner.listCalls, sleeps)
		}
	})

	t.Run("does not retry 404", func(t *testing.T) {
		t.Parallel()

		notFound := &api.HTTPError{StatusCode: http.StatusNotFound}
		inner := &stubService{
			getFn: func(string) (domain.GistRow, error) {
				return domain.GistRow{}, notFound
			},
		}
		svc := NewRetryService(inner, 3, time.Millisecond)
		svc.sleep = func(_ context.Context, _ time.Duration) error {
			t.Fatal("sleep should not be called for non-transient error")
			return nil
		}

		_, err := svc.GetGist(context.Background(), "missing")
		if !errors.Is(err, notFound) || inner.getCalls != 1 {
			t.Fatalf("err=%v getCalls=%d", err, inner.getCalls)
		}
	})

	t.Run("never retries delete", func(t *testing.T) {
		t.Parallel()

		transient := &api.HTTPError{StatusCode: http.StatusServiceUnavailable}
		inner := &stubService{
			deleteFn: func(string) error { return transient },
		}
		svc := NewRetryService(inner, 3, time.Millisecond)

		err := svc.DeleteGist(context.Background(), "g1")
		if !errors.Is(err, transient) || inner.deleteCalls != 1 {
			t.Fatalf("err=%v deleteCalls=%d", err, inner.deleteCalls)
		}
	})
}
