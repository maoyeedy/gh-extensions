package githubapi

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/cli/go-gh/v2/pkg/api"
	"github.com/cli/go-gh/v2/pkg/auth"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
)

type Service interface {
	ListGists(ctx context.Context) ([]domain.GistRow, error)
	GetGist(ctx context.Context, id string) (domain.GistRow, error)
	DeleteGist(ctx context.Context, id string) error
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

func (s *lazyService) ListGists(ctx context.Context) ([]domain.GistRow, error) {
	service, err := s.init(ctx)
	if err != nil {
		return nil, err
	}
	return service.ListGists(ctx)
}

func (s *lazyService) GetGist(ctx context.Context, id string) (domain.GistRow, error) {
	service, err := s.init(ctx)
	if err != nil {
		return domain.GistRow{}, err
	}
	return service.GetGist(ctx, id)
}

func (s *lazyService) DeleteGist(ctx context.Context, id string) error {
	service, err := s.init(ctx)
	if err != nil {
		return err
	}
	return service.DeleteGist(ctx, id)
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
