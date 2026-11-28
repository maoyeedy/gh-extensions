package githubapi

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/cli/go-gh/v2/pkg/api"
	"github.com/cli/go-gh/v2/pkg/auth"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
)

type Service interface {
	ListRepos(ctx context.Context) ([]domain.RepoRow, error)
	GetRepoDetail(ctx context.Context, owner, name string) (domain.RepoDetail, error)
	DeleteRepo(ctx context.Context, owner, name string) error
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

func (s *lazyService) ListRepos(ctx context.Context) ([]domain.RepoRow, error) {
	service, err := s.init(ctx)
	if err != nil {
		return nil, err
	}
	return service.ListRepos(ctx)
}

func (s *lazyService) GetRepoDetail(
	ctx context.Context,
	owner, name string,
) (domain.RepoDetail, error) {
	service, err := s.init(ctx)
	if err != nil {
		return domain.RepoDetail{}, err
	}
	return service.GetRepoDetail(ctx, owner, name)
}

func (s *lazyService) DeleteRepo(ctx context.Context, owner, name string) error {
	service, err := s.init(ctx)
	if err != nil {
		return err
	}
	return service.DeleteRepo(ctx, owner, name)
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

type ProductionOptions struct {
	Host string
}

func NewProductionService() Service {
	return NewProductionServiceWithOptions(ProductionOptions{})
}

// NewProductionServiceWithOptions builds the decorator chain:
// cacheService -> lazyService -> RetryService -> restService.
func NewProductionServiceWithOptions(options ProductionOptions) Service {
	lazy := newLazyService(func() (Service, error) {
		inner, err := newGoGHRESTService(options)
		if err != nil {
			return nil, err
		}
		return NewRetryService(inner, 3, time.Second), nil
	})
	return NewCacheService(lazy)
}

func newGoGHRESTService(options ProductionOptions) (Service, error) {
	host := options.Host
	if host == "" {
		host, _ = auth.DefaultHost()
	}
	client, err := api.NewRESTClient(api.ClientOptions{
		Host: host,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize GitHub REST client: %w", err)
	}
	return newRESTService(client), nil
}
