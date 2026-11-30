package githubapi

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
)

const defaultCacheTTL = 5 * time.Minute

type cacheEntry[T any] struct {
	data   T
	expiry time.Time
}

type reposCacheKey struct {
	listID     string
	withTopics bool
}

type cacheService struct {
	inner Service

	mu           sync.RWMutex
	listsEntry   *cacheEntry[[]domain.StarList]
	reposEntry   map[reposCacheKey]*cacheEntry[[]domain.Repository]
	starredEntry map[bool]*cacheEntry[[]domain.Repository]
	ttl          time.Duration
}

func newCacheService(inner Service) *cacheService {
	return &cacheService{
		inner:        inner,
		reposEntry:   make(map[reposCacheKey]*cacheEntry[[]domain.Repository]),
		starredEntry: make(map[bool]*cacheEntry[[]domain.Repository]),
		ttl:          defaultCacheTTL,
	}
}

func NewCacheService(inner Service) Service {
	return newCacheService(inner)
}

type CacheOptions struct {
	TTL time.Duration
}

func NewCacheServiceWithOptions(inner Service, opts CacheOptions) Service {
	svc := newCacheService(inner)
	if opts.TTL > 0 {
		svc.ttl = opts.TTL
	}
	return svc
}

func (s *cacheService) ListStarLists(
	ctx context.Context,
	options ...domain.ListOptions,
) ([]domain.StarList, error) {
	limit := limitFromOptions(options)
	s.mu.RLock()
	if s.listsEntry != nil && time.Now().Before(s.listsEntry.expiry) {
		data := s.listsEntry.data
		s.mu.RUnlock()
		return applyLimit(data, limit), nil
	}
	s.mu.RUnlock()

	lists, err := s.inner.ListStarLists(ctx, options...)
	if err != nil {
		return nil, err
	}

	// Only cache full fetches: a limited result is a truncated view, and
	// caching it would poison later unlimited calls in the same process.
	if limit <= 0 {
		s.mu.Lock()
		s.listsEntry = &cacheEntry[[]domain.StarList]{
			data:   lists,
			expiry: time.Now().Add(s.ttl),
		}
		s.mu.Unlock()
	}
	return applyLimit(lists, limit), nil
}

func (s *cacheService) ListRepositories(
	ctx context.Context,
	listID string,
	options ...domain.ListOptions,
) ([]domain.Repository, error) {
	limit := limitFromOptions(options)
	key := reposCacheKey{listID: listID, withTopics: withTopicsFromOptions(options)}
	s.mu.RLock()
	if entry, ok := s.reposEntry[key]; ok && time.Now().Before(entry.expiry) {
		data := entry.data
		s.mu.RUnlock()
		return applyLimit(data, limit), nil
	}
	s.mu.RUnlock()

	repos, err := s.inner.ListRepositories(ctx, listID, options...)
	if err != nil {
		return nil, err
	}

	// Only cache full fetches; limited results are a truncated view.
	if limit <= 0 {
		s.mu.Lock()
		s.reposEntry[key] = &cacheEntry[[]domain.Repository]{
			data:   repos,
			expiry: time.Now().Add(s.ttl),
		}
		s.mu.Unlock()
	}
	return applyLimit(repos, limit), nil
}

func (s *cacheService) ListStarredRepositories(
	ctx context.Context,
	options ...domain.ListOptions,
) ([]domain.Repository, error) {
	limit := limitFromOptions(options)
	withTopics := withTopicsFromOptions(options)
	s.mu.RLock()
	if entry, ok := s.starredEntry[withTopics]; ok && time.Now().Before(entry.expiry) {
		data := entry.data
		s.mu.RUnlock()
		return applyLimit(data, limit), nil
	}
	s.mu.RUnlock()

	repos, err := s.inner.ListStarredRepositories(ctx, options...)
	if err != nil {
		return nil, err
	}

	// Only cache full fetches; limited results are a truncated view.
	if limit <= 0 {
		s.mu.Lock()
		s.starredEntry[withTopics] = &cacheEntry[[]domain.Repository]{
			data:   repos,
			expiry: time.Now().Add(s.ttl),
		}
		s.mu.Unlock()
	}
	return applyLimit(repos, limit), nil
}

func (s *cacheService) GetRepositoryMemberships(
	ctx context.Context,
	nameWithOwner string,
) (string, []string, error) {
	return s.inner.GetRepositoryMemberships(ctx, nameWithOwner)
}

func (s *cacheService) DeleteStarList(ctx context.Context, listID string) error {
	if err := s.inner.DeleteStarList(ctx, listID); err != nil {
		return err
	}
	s.mu.Lock()
	s.listsEntry = nil
	delete(s.reposEntry, reposCacheKey{listID: listID, withTopics: false})
	delete(s.reposEntry, reposCacheKey{listID: listID, withTopics: true})
	s.mu.Unlock()
	return nil
}

func (s *cacheService) UpdateRepositoryLists(
	ctx context.Context,
	repoID string,
	listIDs []string,
) error {
	if err := s.inner.UpdateRepositoryLists(ctx, repoID, listIDs); err != nil {
		return err
	}
	s.invalidateAll()
	return nil
}

// Invalidate clears all cached entries. Used by the TUI for manual refresh.
func (s *cacheService) Invalidate() {
	s.invalidateAll()
}

func (s *cacheService) invalidateAll() {
	s.mu.Lock()
	s.listsEntry = nil
	s.reposEntry = make(map[reposCacheKey]*cacheEntry[[]domain.Repository])
	s.starredEntry = make(map[bool]*cacheEntry[[]domain.Repository])
	s.mu.Unlock()
}

// applyLimit returns a caller-owned copy so callers can sort or edit the
// result without reordering the cached slice.
func applyLimit[T any](data []T, limit int) []T {
	if limit > 0 && len(data) > limit {
		data = data[:limit]
	}
	return slices.Clone(data)
}
