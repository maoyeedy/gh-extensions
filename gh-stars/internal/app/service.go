package app

import (
	"context"
	"maps"
	"slices"
	"sync"
	"sync/atomic"

	"golang.org/x/sync/errgroup"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
	"github.com/maoyeedy/gh-extensions/gh-stars/internal/githubapi"
)

type StarListService struct {
	svc githubapi.Service
}

func NewStarListService(svc githubapi.Service) *StarListService {
	return &StarListService{svc: svc}
}

// ListUnlistedRepos returns starred repositories that do not belong to any
// Star List.
func (s *StarListService) ListUnlistedRepos(ctx context.Context) ([]domain.Repository, error) {
	lists, err := s.svc.ListStarLists(ctx)
	if err != nil {
		return nil, err
	}
	index, err := githubapi.LoadMembershipIndex(ctx, s.svc, lists)
	if err != nil {
		return nil, err
	}
	starred, err := s.svc.ListStarredRepositories(ctx)
	if err != nil {
		return nil, err
	}
	unlisted := make([]domain.Repository, 0, len(starred))
	for _, r := range starred {
		if !index.ContainsRepository(r.NameWithOwner) {
			unlisted = append(unlisted, r)
		}
	}
	return unlisted, nil
}

// BulkUpdateRepositoryLists adds and removes the given repositories' list
// memberships in bounded parallel batches over a membership index built from
// uncached reads of every Star List. Per-repository failures are reported in the result, not
// returned as an error; an index load failure marks every repository failed.
func (s *StarListService) BulkUpdateRepositoryLists(
	ctx context.Context,
	nwos []string,
	addIDs, removeIDs []string,
) (succeeded, failed int, failedNWOs []string) {
	// The write replaces each repository's whole membership set, so build it
	// from fresh reads: a cached index would revert changes made elsewhere.
	if inv, ok := s.svc.(interface{ Invalidate() }); ok {
		inv.Invalidate()
	}
	allLists, err := s.svc.ListStarLists(ctx)
	if err != nil {
		return 0, len(nwos), append([]string(nil), nwos...)
	}
	index, err := githubapi.LoadMembershipIndex(ctx, s.svc, allLists)
	if err != nil {
		return 0, len(nwos), append([]string(nil), nwos...)
	}

	var succeededAtomic, failedAtomic atomic.Int64
	var mu sync.Mutex
	group, groupCtx := errgroup.WithContext(ctx)
	group.SetLimit(5)
	for _, nwo := range nwos {
		group.Go(func() error {
			repoID, memberships, err := index.RepositoryMemberships(groupCtx, s.svc, nwo)
			if err == nil {
				for _, id := range addIDs {
					memberships[id] = struct{}{}
				}
				for _, id := range removeIDs {
					delete(memberships, id)
				}
				err = s.svc.UpdateRepositoryLists(
					groupCtx,
					repoID,
					slices.Sorted(maps.Keys(memberships)),
				)
			}
			if err != nil {
				failedAtomic.Add(1)
				mu.Lock()
				failedNWOs = append(failedNWOs, nwo)
				mu.Unlock()
				return nil
			}
			succeededAtomic.Add(1)
			return nil
		})
	}
	_ = group.Wait()
	return int(succeededAtomic.Load()), int(failedAtomic.Load()), failedNWOs
}
