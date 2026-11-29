package githubapi

import (
	"context"
	"time"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
	"github.com/maoyeedy/gh-extensions/internal/ghapi"
)

// RetryService wraps a Service and adds retry logic for transient errors on
// read-only methods. Mutation methods pass through without retry.
type RetryService struct {
	inner       Service
	maxAttempts int
	baseDelay   time.Duration
	sleep       func(ctx context.Context, d time.Duration) error
}

func NewRetryService(inner Service, maxAttempts int, baseDelay time.Duration) *RetryService {
	if maxAttempts < 1 {
		maxAttempts = 1
	}
	return &RetryService{
		inner:       inner,
		maxAttempts: maxAttempts,
		baseDelay:   baseDelay,
		sleep:       ghapi.SleepWithContext,
	}
}

func retryCall[T any](
	ctx context.Context,
	s *RetryService,
	fn func() (T, error),
) (T, error) {
	return ghapi.Do(ctx, ghapi.RetryConfig{
		MaxAttempts: s.maxAttempts,
		BaseDelay:   s.baseDelay,
		IsTransient: ghapi.IsTransientRESTError,
		Sleep:       s.sleep,
	}, fn)
}

func (s *RetryService) ListGists(ctx context.Context) ([]domain.GistRow, error) {
	return retryCall(ctx, s, func() ([]domain.GistRow, error) {
		return s.inner.ListGists(ctx)
	})
}

func (s *RetryService) GetGist(ctx context.Context, id string) (domain.GistRow, error) {
	return retryCall(ctx, s, func() (domain.GistRow, error) {
		return s.inner.GetGist(ctx, id)
	})
}

func (s *RetryService) DeleteGist(ctx context.Context, id string) error {
	return s.inner.DeleteGist(ctx, id)
}
