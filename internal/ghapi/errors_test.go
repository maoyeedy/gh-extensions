package ghapi

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/cli/go-gh/v2/pkg/api"

	"github.com/maoyeedy/gh-extensions/internal/gherrors"
)

func TestNormalizeError(t *testing.T) {
	t.Parallel()

	plainErr := errors.New("connection reset")
	http500 := &api.HTTPError{StatusCode: 500}
	gqlOther := &api.GraphQLError{
		Errors: []api.GraphQLErrorItem{{Message: "field does not exist"}},
	}

	hRetry := http.Header{}
	hRetry.Set("Retry-After", "5")
	hZero := http.Header{}
	hZero.Set("X-RateLimit-Remaining", "0")

	tests := []struct {
		name           string
		err            error
		wantTarget     error
		wantSame       error
		wantRetryAfter time.Duration
	}{
		{name: "nil returns nil", err: nil},
		{
			name:       "http 401 maps to ErrAuth",
			err:        &api.HTTPError{StatusCode: 401},
			wantTarget: gherrors.ErrAuth,
		},
		{
			name:       "http 403 without rate limit maps to ErrAuth",
			err:        &api.HTTPError{StatusCode: 403, Headers: http.Header{}},
			wantTarget: gherrors.ErrAuth,
		},
		{
			name:           "http 403 with Retry-After maps to ErrRateLimited",
			err:            &api.HTTPError{StatusCode: 403, Headers: hRetry},
			wantTarget:     gherrors.ErrRateLimited,
			wantRetryAfter: 5 * time.Second,
		},
		{
			name:       "http 403 with X-RateLimit-Remaining=0 maps to ErrRateLimited",
			err:        &api.HTTPError{StatusCode: 403, Headers: hZero},
			wantTarget: gherrors.ErrRateLimited,
		},
		{
			name:       "http 404 maps to ErrNotFound",
			err:        &api.HTTPError{StatusCode: 404},
			wantTarget: gherrors.ErrNotFound,
		},
		{
			name:           "http 429 with Retry-After maps to ErrRateLimited",
			err:            &api.HTTPError{StatusCode: 429, Headers: hRetry},
			wantTarget:     gherrors.ErrRateLimited,
			wantRetryAfter: 5 * time.Second,
		},
		{
			name:       "http 429 without Retry-After maps to ErrRateLimited",
			err:        &api.HTTPError{StatusCode: 429, Headers: http.Header{}},
			wantTarget: gherrors.ErrRateLimited,
		},
		{name: "http 500 passes through unchanged", err: http500, wantSame: http500},
		{
			name: "graphql unauthorized maps to ErrAuth",
			err: &api.GraphQLError{
				Errors: []api.GraphQLErrorItem{{Message: "Unauthorized request"}},
			},
			wantTarget: gherrors.ErrAuth,
		},
		{
			name: "graphql authentication maps to ErrAuth",
			err: &api.GraphQLError{
				Errors: []api.GraphQLErrorItem{{Message: "Requires authentication"}},
			},
			wantTarget: gherrors.ErrAuth,
		},
		{
			name: "graphql bad credentials maps to ErrAuth",
			err: &api.GraphQLError{
				Errors: []api.GraphQLErrorItem{{Message: "Bad credentials"}},
			},
			wantTarget: gherrors.ErrAuth,
		},
		{
			name: "graphql not found maps to ErrNotFound",
			err: &api.GraphQLError{
				Errors: []api.GraphQLErrorItem{
					{Message: "Could not resolve to a Repository: not found"},
				},
			},
			wantTarget: gherrors.ErrNotFound,
		},
		{
			name: "graphql rate limit maps to ErrRateLimited",
			err: &api.GraphQLError{
				Errors: []api.GraphQLErrorItem{{Message: "API rate limit exceeded"}},
			},
			wantTarget: gherrors.ErrRateLimited,
		},
		{
			name:     "graphql unrelated message passes through unchanged",
			err:      gqlOther,
			wantSame: gqlOther,
		},
		{name: "plain error passes through unchanged", err: plainErr, wantSame: plainErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := NormalizeError(tt.err, "repository")
			if tt.err == nil {
				if got != nil {
					t.Fatalf("NormalizeError(nil) = %v, want nil", got)
				}
				return
			}
			if tt.wantTarget != nil && !errors.Is(got, tt.wantTarget) {
				t.Fatalf(
					"NormalizeError(%v) = %v, want errors.Is(..., %v)",
					tt.err, got, tt.wantTarget,
				)
			}
			if tt.wantSame != nil && !errors.Is(got, tt.wantSame) {
				t.Fatalf("NormalizeError(%v) = %v, want %v", tt.err, got, tt.wantSame)
			}
			if tt.wantRetryAfter > 0 {
				var rl *gherrors.RateLimitError
				if !errors.As(got, &rl) || rl.RetryAfter != tt.wantRetryAfter {
					t.Fatalf("RateLimitError = %+v, want RetryAfter=%v", rl, tt.wantRetryAfter)
				}
			}
		})
	}
}
