package githubapi

import (
	"context"
	"time"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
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

func (s *RetryService) ListRepos(ctx context.Context) ([]domain.RepoRow, error) {
	return retryCall(ctx, s, func() ([]domain.RepoRow, error) {
		return s.inner.ListRepos(ctx)
	})
}

func (s *RetryService) GetRepoDetail(
	ctx context.Context,
	owner, name string,
) (domain.RepoDetail, error) {
	return retryCall(ctx, s, func() (domain.RepoDetail, error) {
		return s.inner.GetRepoDetail(ctx, owner, name)
	})
}

func (s *RetryService) DeleteRepo(ctx context.Context, owner, name string) error {
	return s.inner.DeleteRepo(ctx, owner, name)
}
