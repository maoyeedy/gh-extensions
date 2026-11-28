package githubapi

import (
	"context"
	"sync"
	"time"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
)

const defaultCacheTTL = 5 * time.Minute

type cacheEntry[T any] struct {
	data   T
	expiry time.Time
}

type cacheService struct {
	inner Service

	mu          sync.RWMutex
	listEntry   *cacheEntry[[]domain.RepoRow]
	detailEntry map[string]*cacheEntry[domain.RepoDetail]
	ttl         time.Duration
	now         func() time.Time
}

type CacheOptions struct {
	TTL time.Duration
	Now func() time.Time
}

func newCacheService(inner Service) *cacheService {
	return &cacheService{
		inner:       inner,
		detailEntry: make(map[string]*cacheEntry[domain.RepoDetail]),
		ttl:         defaultCacheTTL,
		now:         time.Now,
	}
}

func NewCacheService(inner Service) Service {
	return newCacheService(inner)
}

func NewCacheServiceWithOptions(inner Service, opts CacheOptions) Service {
	svc := newCacheService(inner)
	if opts.TTL > 0 {
		svc.ttl = opts.TTL
	}
	if opts.Now != nil {
		svc.now = opts.Now
	}
	return svc
}

func detailCacheKey(owner, name string) string {
	return owner + "/" + name
}

func (s *cacheService) ListRepos(ctx context.Context) ([]domain.RepoRow, error) {
	now := s.now()
	s.mu.RLock()
	if s.listEntry != nil && now.Before(s.listEntry.expiry) {
		data := cloneRepoRows(s.listEntry.data)
		s.mu.RUnlock()
		return data, nil
	}
	s.mu.RUnlock()

	repos, err := s.inner.ListRepos(ctx)
	if err != nil {
		return nil, err
	}

	s.mu.Lock()
	s.listEntry = &cacheEntry[[]domain.RepoRow]{
		data:   cloneRepoRows(repos),
		expiry: s.now().Add(s.ttl),
	}
	s.mu.Unlock()
	return repos, nil
}

func (s *cacheService) GetRepoDetail(
	ctx context.Context,
	owner, name string,
) (domain.RepoDetail, error) {
	key := detailCacheKey(owner, name)
	now := s.now()
	s.mu.RLock()
	if entry, ok := s.detailEntry[key]; ok && now.Before(entry.expiry) {
		data := cloneRepoDetail(entry.data)
		s.mu.RUnlock()
		return data, nil
	}
	s.mu.RUnlock()

	detail, err := s.inner.GetRepoDetail(ctx, owner, name)
	if err != nil {
		return domain.RepoDetail{}, err
	}

	s.mu.Lock()
	s.detailEntry[key] = &cacheEntry[domain.RepoDetail]{
		data:   cloneRepoDetail(detail),
		expiry: s.now().Add(s.ttl),
	}
	s.mu.Unlock()
	return detail, nil
}

func (s *cacheService) DeleteRepo(ctx context.Context, owner, name string) error {
	if err := s.inner.DeleteRepo(ctx, owner, name); err != nil {
		return err
	}
	s.mu.Lock()
	s.listEntry = nil
	delete(s.detailEntry, detailCacheKey(owner, name))
	s.mu.Unlock()
	return nil
}

// Invalidate clears all cached entries. Used by the TUI for manual refresh
// and post-mutation reload.
func (s *cacheService) Invalidate() {
	s.mu.Lock()
	s.listEntry = nil
	s.detailEntry = make(map[string]*cacheEntry[domain.RepoDetail])
	s.mu.Unlock()
}

func cloneRepoRow(r domain.RepoRow) domain.RepoRow {
	if len(r.Topics) > 0 {
		topics := make([]string, len(r.Topics))
		copy(topics, r.Topics)
		r.Topics = topics
	}
	return r
}

func cloneRepoRows(rows []domain.RepoRow) []domain.RepoRow {
	if len(rows) == 0 {
		return nil
	}
	out := make([]domain.RepoRow, len(rows))
	for i, row := range rows {
		out[i] = cloneRepoRow(row)
	}
	return out
}

func cloneRepoDetail(d domain.RepoDetail) domain.RepoDetail {
	if len(d.RootEntries) > 0 {
		entries := make([]domain.RootEntry, len(d.RootEntries))
		copy(entries, d.RootEntries)
		d.RootEntries = entries
	}
	return d
}
