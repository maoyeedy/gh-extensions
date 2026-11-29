package githubapi

import (
	"context"
	"time"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
	"github.com/maoyeedy/gh-extensions/internal/ghapi"
)

// RetryService wraps a Service and adds retry logic for transient errors on
// read-only methods.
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
