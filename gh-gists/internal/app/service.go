package app

import (
	"context"
	"errors"
	"sync"

	"golang.org/x/sync/errgroup"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
	"github.com/maoyeedy/gh-extensions/gh-gists/internal/githubapi"
)

const bulkDeleteConcurrency = 5

type GistService struct {
	svc githubapi.Service
}

func NewGistService(svc githubapi.Service) *GistService {
	return &GistService{
		svc: svc,
	}
}

func (s *GistService) ListGists(ctx context.Context) ([]domain.GistRow, error) {
	if s.svc == nil {
		return nil, errors.New("GitHub service is not configured")
	}
	return s.svc.ListGists(ctx)
}

func (s *GistService) GetGist(ctx context.Context, id string) (domain.GistRow, error) {
	if s.svc == nil {
		return domain.GistRow{}, errors.New("GitHub service is not configured")
	}
	return s.svc.GetGist(ctx, id)
}

func (s *GistService) DeleteGist(ctx context.Context, id string) error {
	if s.svc == nil {
		return errors.New("GitHub service is not configured")
	}
	return s.svc.DeleteGist(ctx, id)
}

type DeleteResult struct {
	Succeeded []string
	Failed    map[string]error
}

// DeleteGists deletes the given gist IDs concurrently and records per-ID
// outcomes so partial failures can be reported to the caller.
func (s *GistService) DeleteGists(ctx context.Context, ids []string) DeleteResult {
	res := DeleteResult{
		Failed: make(map[string]error),
	}
	if len(ids) == 0 {
		return res
	}
	if s.svc == nil {
		err := errors.New("GitHub service is not configured")
		for _, id := range ids {
			res.Failed[id] = err
		}
		return res
	}

	var mu sync.Mutex
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(bulkDeleteConcurrency)

	for _, id := range ids {
		gistID := id
		g.Go(func() error {
			if err := gctx.Err(); err != nil {
				mu.Lock()
				res.Failed[gistID] = err
				mu.Unlock()
				return nil
			}
			err := s.svc.DeleteGist(gctx, gistID)
			mu.Lock()
			if err != nil {
				res.Failed[gistID] = err
			} else {
				res.Succeeded = append(res.Succeeded, gistID)
			}
			mu.Unlock()
			return nil
		})
	}
	_ = g.Wait()
	return res
}

func (s *GistService) Invalidate() {
	if inv, ok := s.svc.(interface{ Invalidate() }); ok {
		inv.Invalidate()
	}
}
