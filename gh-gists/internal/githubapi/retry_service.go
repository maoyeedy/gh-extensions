package githubapi

import (
	"context"
	"time"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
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
		sleep:       sleepWithContext,
	}
}

func retryCall[T any](
	ctx context.Context,
	s *RetryService,
	fn func() (T, error),
) (T, error) {
	var zero T
	var lastErr error
	for attempt := 0; attempt < s.maxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return zero, err
		}
		val, err := fn()
		if err == nil {
			return val, nil
		}
		lastErr = err
		if !isTransientRESTError(err) {
			return zero, err
		}
		if attempt == s.maxAttempts-1 {
			break
		}
		delay := retryAfterDelay(err)
		if delay == 0 {
			delay = backoffWithJitter(s.baseDelay, attempt)
		}
		if err := s.sleep(ctx, delay); err != nil {
			return zero, err
		}
	}
	return zero, lastErr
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
