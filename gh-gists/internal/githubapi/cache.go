package githubapi

import (
	"context"
	"sync"
	"time"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
)

const defaultCacheTTL = 5 * time.Minute

type cacheEntry[T any] struct {
	data   T
	expiry time.Time
}

type cacheService struct {
	inner Service

	mu        sync.RWMutex
	listEntry *cacheEntry[[]domain.GistRow]
	gistEntry map[string]*cacheEntry[domain.GistRow]
	ttl       time.Duration
	now       func() time.Time
}

type CacheOptions struct {
	TTL time.Duration
	Now func() time.Time
}

func newCacheService(inner Service) *cacheService {
	return &cacheService{
		inner:     inner,
		gistEntry: make(map[string]*cacheEntry[domain.GistRow]),
		ttl:       defaultCacheTTL,
		now:       time.Now,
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

func (s *cacheService) ListGists(ctx context.Context) ([]domain.GistRow, error) {
	now := s.now()
	s.mu.RLock()
	if s.listEntry != nil && now.Before(s.listEntry.expiry) {
		data := cloneGistRows(s.listEntry.data)
		s.mu.RUnlock()
		return data, nil
	}
	s.mu.RUnlock()

	gists, err := s.inner.ListGists(ctx)
	if err != nil {
		return nil, err
	}

	s.mu.Lock()
	s.listEntry = &cacheEntry[[]domain.GistRow]{
		data:   cloneGistRows(gists),
		expiry: s.now().Add(s.ttl),
	}
	s.mu.Unlock()
	return gists, nil
}

func (s *cacheService) GetGist(ctx context.Context, id string) (domain.GistRow, error) {
	now := s.now()
	s.mu.RLock()
	if entry, ok := s.gistEntry[id]; ok && now.Before(entry.expiry) {
		data := cloneGistRow(entry.data)
		s.mu.RUnlock()
		return data, nil
	}
	s.mu.RUnlock()

	gist, err := s.inner.GetGist(ctx, id)
	if err != nil {
		return domain.GistRow{}, err
	}

	s.mu.Lock()
	s.gistEntry[id] = &cacheEntry[domain.GistRow]{
		data:   cloneGistRow(gist),
		expiry: s.now().Add(s.ttl),
	}
	s.mu.Unlock()
	return gist, nil
}

func (s *cacheService) DeleteGist(ctx context.Context, id string) error {
	if err := s.inner.DeleteGist(ctx, id); err != nil {
		return err
	}
	s.mu.Lock()
	s.listEntry = nil
	delete(s.gistEntry, id)
	s.mu.Unlock()
	return nil
}

// Invalidate clears all cached entries. Used by the TUI for manual refresh
// and after external edits.
func (s *cacheService) Invalidate() {
	s.mu.Lock()
	s.listEntry = nil
	s.gistEntry = make(map[string]*cacheEntry[domain.GistRow])
	s.mu.Unlock()
}

func cloneGistRow(g domain.GistRow) domain.GistRow {
	if len(g.Files) > 0 {
		files := make([]domain.GistFile, len(g.Files))
		copy(files, g.Files)
		g.Files = files
	}
	return g
}

func cloneGistRows(rows []domain.GistRow) []domain.GistRow {
	if len(rows) == 0 {
		return nil
	}
	out := make([]domain.GistRow, len(rows))
	for i, row := range rows {
		out[i] = cloneGistRow(row)
	}
	return out
}
