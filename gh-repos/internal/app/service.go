package app

import (
	"context"
	"errors"
	"sync"

	"golang.org/x/sync/errgroup"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
	"github.com/maoyeedy/gh-extensions/gh-repos/internal/githubapi"
)

const bulkDeleteConcurrency = 5

type RepoService struct {
	svc githubapi.Service
}

func NewRepoService(svc githubapi.Service) *RepoService {
	return &RepoService{
		svc: svc,
	}
}

func (s *RepoService) ListRepos(ctx context.Context) ([]domain.RepoRow, error) {
	if s.svc == nil {
		return nil, errors.New("GitHub service is not configured")
	}
	return s.svc.ListRepos(ctx)
}

func (s *RepoService) GetRepoDetail(
	ctx context.Context,
	owner, name string,
) (domain.RepoDetail, error) {
	if s.svc == nil {
		return domain.RepoDetail{}, errors.New("GitHub service is not configured")
	}
	return s.svc.GetRepoDetail(ctx, owner, name)
}

func (s *RepoService) DeleteRepo(ctx context.Context, owner, name string) error {
	if s.svc == nil {
		return errors.New("GitHub service is not configured")
	}
	return s.svc.DeleteRepo(ctx, owner, name)
}

type DeleteResult struct {
	Succeeded []string
	Failed    map[string]error
}

// DeleteRepos deletes the given repositories concurrently and records per-repo
// outcomes so partial failures can be reported to the caller.
func (s *RepoService) DeleteRepos(ctx context.Context, repos []domain.RepoRow) DeleteResult {
	res := DeleteResult{
		Failed: make(map[string]error),
	}
	if len(repos) == 0 {
		return res
	}
	if s.svc == nil {
		err := errors.New("GitHub service is not configured")
		for _, r := range repos {
			res.Failed[r.FullName] = err
		}
		return res
	}

	var mu sync.Mutex
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(bulkDeleteConcurrency)

	for _, r := range repos {
		repo := r
		g.Go(func() error {
			if err := gctx.Err(); err != nil {
				mu.Lock()
				res.Failed[repo.FullName] = err
				mu.Unlock()
				return nil
			}
			err := s.svc.DeleteRepo(gctx, repo.Owner, repo.Name)
			mu.Lock()
			if err != nil {
				res.Failed[repo.FullName] = err
			} else {
				res.Succeeded = append(res.Succeeded, repo.FullName)
			}
			mu.Unlock()
			return nil
		})
	}
	_ = g.Wait()
	return res
}

func (s *RepoService) Invalidate() {
	if inv, ok := s.svc.(interface{ Invalidate() }); ok {
		inv.Invalidate()
	}
}
