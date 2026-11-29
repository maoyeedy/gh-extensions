package githubapi

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/cli/go-gh/v2/pkg/api"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
)

// fakeRetryInner scripts a sequence of errors across calls and records the
// total call count.
type fakeRetryInner struct {
	mu    sync.Mutex
	errs  []error // returned in order; the last entry repeats once exhausted
	calls int
}

func (f *fakeRetryInner) next() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	idx := f.calls
	if idx >= len(f.errs) {
		idx = len(f.errs) - 1
	}
	f.calls++
	return f.errs[idx]
}

func (f *fakeRetryInner) totalCalls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

func (f *fakeRetryInner) ListStarLists(
	_ context.Context,
	_ ...domain.ListOptions,
) ([]domain.StarList, error) {
	if err := f.next(); err != nil {
		return nil, err
	}
	return []domain.StarList{{ID: "UL_1", Name: "list"}}, nil
}

func (f *fakeRetryInner) ListRepositories(
	_ context.Context,
	_ string,
	_ ...domain.ListOptions,
) ([]domain.Repository, error) {
	if err := f.next(); err != nil {
		return nil, err
	}
	return []domain.Repository{{ID: "R_1", NameWithOwner: "owner/repo"}}, nil
}

func (f *fakeRetryInner) ListStarredRepositories(
	_ context.Context,
	_ ...domain.ListOptions,
) ([]domain.Repository, error) {
	if err := f.next(); err != nil {
		return nil, err
	}
	return []domain.Repository{{ID: "R_1", NameWithOwner: "owner/repo"}}, nil
}

func (f *fakeRetryInner) GetRepositoryMemberships(
	_ context.Context,
	_ string,
) (string, []string, error) {
	if err := f.next(); err != nil {
		return "", nil, err
	}
	return "R_1", nil, nil
}

func (f *fakeRetryInner) DeleteStarList(_ context.Context, _ string) error {
	return nil
}

func (f *fakeRetryInner) UpdateRepositoryLists(
	_ context.Context,
	_ string,
	_ []string,
) error {
	return nil
}

// retryMethods returns one driver per retried Service method so the retry
// table covers every read path RetryService wraps.
func retryMethods() map[string]func(ctx context.Context, svc Service) error {
	return map[string]func(ctx context.Context, svc Service) error{
		"ListStarLists": func(ctx context.Context, svc Service) error {
			_, err := svc.ListStarLists(ctx)
			return err
		},
		"ListRepositories": func(ctx context.Context, svc Service) error {
			_, err := svc.ListRepositories(ctx, "UL_1")
			return err
		},
		"ListStarredRepositories": func(ctx context.Context, svc Service) error {
			_, err := svc.ListStarredRepositories(ctx)
			return err
		},
		"GetRepositoryMemberships": func(ctx context.Context, svc Service) error {
			_, _, err := svc.GetRepositoryMemberships(ctx, "owner/repo")
			return err
		},
	}
}

// retryAfterError builds a transient HTTP error carrying Retry-After.
func retryAfterError(d time.Duration) error {
	h := http.Header{}
	h.Set("Retry-After", strconv.Itoa(int(d.Seconds())))
	return &api.HTTPError{StatusCode: 429, Headers: h}
}

func TestRetryServiceRetries(t *testing.T) {
	t.Parallel()

	transient := errors.New("secondary rate limit exceeded")
	permanent := errors.New("not found")

	tests := []struct {
		name           string
		errs           []error
		cancelBefore   bool
		cancelInSleep  bool
		wantErr        error
		wantCalls      int
		wantSleeps     int
		wantSleepDelay time.Duration
	}{
		{
			name:      "success on first call",
			errs:      []error{nil},
			wantCalls: 1,
		},
		{
			name:       "transient then success",
			errs:       []error{transient, transient, nil},
			wantCalls:  3,
			wantSleeps: 2,
		},
		{
			name:       "transient exhausts attempts",
			errs:       []error{transient},
			wantErr:    transient,
			wantCalls:  3,
			wantSleeps: 2,
		},
		{
			name:      "non-transient returns immediately",
			errs:      []error{permanent},
			wantErr:   permanent,
			wantCalls: 1,
		},
		{
			name:           "retry-after header sets sleep duration",
			errs:           []error{retryAfterError(5 * time.Second), nil},
			wantCalls:      2,
			wantSleeps:     1,
			wantSleepDelay: 5 * time.Second,
		},
		{
			name:         "context already canceled",
			errs:         []error{nil},
			cancelBefore: true,
			wantErr:      context.Canceled,
			wantCalls:    0,
		},
		{
			name:          "context canceled during backoff",
			errs:          []error{transient},
			cancelInSleep: true,
			wantErr:       context.Canceled,
			wantCalls:     1,
			wantSleeps:    1,
		},
	}

	methods := retryMethods()
	for _, tt := range tests {
		for method, call := range methods {
			t.Run(tt.name+"/"+method, func(t *testing.T) {
				t.Parallel()

				inner := &fakeRetryInner{errs: tt.errs}
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				if tt.cancelBefore {
					cancel()
				}

				var sleepDelays []time.Duration
				svc := NewRetryService(inner, 3, time.Second)
				svc.sleep = func(sctx context.Context, d time.Duration) error {
					sleepDelays = append(sleepDelays, d)
					if tt.cancelInSleep {
						cancel()
						return sctx.Err()
					}
					return nil
				}

				err := call(ctx, svc)

				if tt.wantErr == nil {
					if err != nil {
						t.Fatalf("%s: unexpected error: %v", method, err)
					}
				} else if !errors.Is(err, tt.wantErr) {
					t.Fatalf("%s: error = %v, want %v", method, err, tt.wantErr)
				}
				if got := inner.totalCalls(); got != tt.wantCalls {
					t.Fatalf("%s: inner calls = %d, want %d", method, got, tt.wantCalls)
				}
				if len(sleepDelays) != tt.wantSleeps {
					t.Fatalf("%s: sleeps = %d, want %d", method, len(sleepDelays), tt.wantSleeps)
				}
				if tt.wantSleepDelay > 0 && sleepDelays[0] != tt.wantSleepDelay {
					t.Fatalf(
						"%s: sleep delay = %v, want %v",
						method, sleepDelays[0], tt.wantSleepDelay,
					)
				}
			})
		}
	}
}
