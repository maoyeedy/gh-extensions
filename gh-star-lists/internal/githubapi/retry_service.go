package githubapi

import (
	"context"
	"time"

	"github.com/maoyeedy/gh-extensions/gh-star-lists/internal/domain"
)

// RetryService wraps a Service and adds retry logic for transient errors on
// read-only methods. Mutation methods pass through without retry since they
// are not idempotent.
type RetryService struct {
	inner       Service
	maxAttempts int
	baseDelay   time.Duration
	// sleep is injectable so tests can drive backoff without real waits;
	// production uses sleepWithContext.
	sleep func(ctx context.Context, d time.Duration) error
}

// NewRetryService returns a RetryService that retries read methods up to
// maxAttempts times with exponential backoff starting at baseDelay.
func NewRetryService(inner Service, maxAttempts int, baseDelay time.Duration) *RetryService {
	return &RetryService{
		inner:       inner,
		maxAttempts: maxAttempts,
		baseDelay:   baseDelay,
		sleep:       sleepWithContext,
	}
}

type repoMemberships struct {
	id      string
	listIDs []string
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
		if !isTransientGraphQLError(err) {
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

func (s *RetryService) ListStarLists(
	ctx context.Context,
	options ...domain.ListOptions,
) ([]domain.StarList, error) {
	return retryCall(ctx, s, func() ([]domain.StarList, error) {
		return s.inner.ListStarLists(ctx, options...)
	})
}

func (s *RetryService) ListRepositories(
	ctx context.Context,
	listID string,
	options ...domain.ListOptions,
) ([]domain.Repository, error) {
	return retryCall(ctx, s, func() ([]domain.Repository, error) {
		return s.inner.ListRepositories(ctx, listID, options...)
	})
}

func (s *RetryService) ListStarredRepositories(
	ctx context.Context,
	options ...domain.ListOptions,
) ([]domain.Repository, error) {
	return retryCall(ctx, s, func() ([]domain.Repository, error) {
		return s.inner.ListStarredRepositories(ctx, options...)
	})
}

func (s *RetryService) GetRepositoryMemberships(
	ctx context.Context,
	nameWithOwner string,
) (string, []string, error) {
	res, err := retryCall(ctx, s, func() (repoMemberships, error) {
		id, listIDs, err := s.inner.GetRepositoryMemberships(ctx, nameWithOwner)
		return repoMemberships{id: id, listIDs: listIDs}, err
	})
	return res.id, res.listIDs, err
}

func (s *RetryService) DeleteStarList(ctx context.Context, listID string) error {
	return s.inner.DeleteStarList(ctx, listID)
}

func (s *RetryService) UpdateRepositoryLists(
	ctx context.Context,
	repoID string,
	listIDs []string,
) error {
	return s.inner.UpdateRepositoryLists(ctx, repoID, listIDs)
}
