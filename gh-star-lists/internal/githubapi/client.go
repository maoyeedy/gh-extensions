package githubapi

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/cli/go-gh/v2/pkg/api"
	"github.com/cli/go-gh/v2/pkg/auth"
	"github.com/maoyeedy/gh-extensions/gh-star-lists/internal/domain"
)

var ErrInaccessibleList = errors.New("GitHub Star List is inaccessible or is not a UserList")

type Service interface {
	ListStarLists(ctx context.Context, options ...domain.ListOptions) ([]domain.StarList, error)
	ListRepositories(
		ctx context.Context,
		listID string,
		options ...domain.ListOptions,
	) ([]domain.Repository, error)
	ListStarredRepositories(
		ctx context.Context,
		options ...domain.ListOptions,
	) ([]domain.Repository, error)
	GetRepositoryMemberships(ctx context.Context, nameWithOwner string) (string, []string, error)
	DeleteStarList(ctx context.Context, listID string) error
	UpdateRepositoryLists(ctx context.Context, repoID string, listIDs []string) error
}

type serviceConstructor func() (Service, error)

type lazyService struct {
	once        sync.Once
	constructor serviceConstructor
	service     Service
	err         error
}

func newLazyService(constructor serviceConstructor) *lazyService {
	return &lazyService{constructor: constructor}
}

func (s *lazyService) ListStarLists(
	ctx context.Context,
	options ...domain.ListOptions,
) ([]domain.StarList, error) {
	service, err := s.init(ctx)
	if err != nil {
		return nil, err
	}
	return service.ListStarLists(ctx, options...)
}

func (s *lazyService) ListRepositories(
	ctx context.Context,
	listID string,
	options ...domain.ListOptions,
) ([]domain.Repository, error) {
	service, err := s.init(ctx)
	if err != nil {
		return nil, err
	}
	return service.ListRepositories(ctx, listID, options...)
}

func (s *lazyService) ListStarredRepositories(
	ctx context.Context,
	options ...domain.ListOptions,
) ([]domain.Repository, error) {
	service, err := s.init(ctx)
	if err != nil {
		return nil, err
	}
	return service.ListStarredRepositories(ctx, options...)
}

func (s *lazyService) GetRepositoryMemberships(
	ctx context.Context,
	nameWithOwner string,
) (string, []string, error) {
	service, err := s.init(ctx)
	if err != nil {
		return "", nil, err
	}
	return service.GetRepositoryMemberships(ctx, nameWithOwner)
}

func (s *lazyService) DeleteStarList(ctx context.Context, listID string) error {
	service, err := s.init(ctx)
	if err != nil {
		return err
	}
	return service.DeleteStarList(ctx, listID)
}

func (s *lazyService) UpdateRepositoryLists(
	ctx context.Context,
	repoID string,
	listIDs []string,
) error {
	service, err := s.init(ctx)
	if err != nil {
		return err
	}
	return service.UpdateRepositoryLists(ctx, repoID, listIDs)
}

func (s *lazyService) init(ctx context.Context) (Service, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.once.Do(func() {
		if s.constructor == nil {
			s.err = errors.New("GitHub service constructor is not configured")
			return
		}
		s.service, s.err = s.constructor()
		if s.err == nil && s.service == nil {
			s.err = errors.New("GitHub service constructor returned nil service")
		}
	})
	return s.service, s.err
}

func NewProductionService() Service {
	lazy := newLazyService(func() (Service, error) {
		inner, err := newGoGHGraphQLService()
		if err != nil {
			return nil, err
		}
		return NewRetryService(inner, 3, time.Second), nil
	})
	return NewCacheServiceWithOptions(lazy, CacheOptions{TTL: 5 * time.Minute})
}

func newGoGHGraphQLService() (Service, error) {
	host, _ := auth.DefaultHost()
	client, err := api.NewGraphQLClient(api.ClientOptions{
		Host: host,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize GitHub GraphQL client: %w", err)
	}
	return newGraphQLService(client, 100, host), nil
}

type graphQLDoer interface {
	DoWithContext(ctx context.Context, query string, variables map[string]any, response any) error
}

// ModifyRepositoryMemberships fetches the current list memberships for a
// repository, applies the given additions and removals to the membership set,
// and persists the result through svc.UpdateRepositoryLists.
func ModifyRepositoryMemberships(
	ctx context.Context,
	svc Service,
	nameWithOwner string,
	addIDs, removeIDs []string,
) error {
	repoID, currentIDs, err := svc.GetRepositoryMemberships(ctx, nameWithOwner)
	if err != nil {
		return err
	}
	next := make(map[string]struct{}, len(currentIDs)+len(addIDs))
	for _, id := range currentIDs {
		next[id] = struct{}{}
	}
	for _, id := range addIDs {
		next[id] = struct{}{}
	}
	for _, id := range removeIDs {
		delete(next, id)
	}
	return svc.UpdateRepositoryLists(ctx, repoID, slices.Sorted(maps.Keys(next)))
}
