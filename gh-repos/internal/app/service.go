package app

import (
	"context"
	"errors"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
	"github.com/maoyeedy/gh-extensions/gh-repos/internal/githubapi"
)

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

func (s *RepoService) Invalidate() {
	if inv, ok := s.svc.(interface{ Invalidate() }); ok {
		inv.Invalidate()
	}
}
