package ghapi

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/cli/go-gh/v2/pkg/api"
)

func TestDo(t *testing.T) {
	t.Parallel()

	t.Run("retries transient error then succeeds", func(t *testing.T) {
		t.Parallel()
		calls := 0
		var sleeps []time.Duration
		got, err := Do(context.Background(), RetryConfig{
			MaxAttempts: 3,
			BaseDelay:   time.Second,
			IsTransient: IsTransientRESTError,
			Sleep: func(_ context.Context, d time.Duration) error {
				sleeps = append(sleeps, d)
				return nil
			},
		}, func() (string, error) {
			calls++
			if calls < 3 {
				return "", &api.HTTPError{StatusCode: http.StatusServiceUnavailable}
			}
			return "ok", nil
		})
		if err != nil || got != "ok" || calls != 3 || len(sleeps) != 2 {
			t.Fatalf("got=(%q,%v) calls=%d sleeps=%v", got, err, calls, sleeps)
		}
	})

	t.Run("stops immediately on non-transient error", func(t *testing.T) {
		t.Parallel()
		calls := 0
		want := errors.New("bad request")
		_, err := Do(context.Background(), RetryConfig{
			MaxAttempts: 3,
			BaseDelay:   time.Second,
			IsTransient: IsTransientRESTError,
			Sleep: func(_ context.Context, _ time.Duration) error {
				t.Fatal("unexpected sleep")
				return nil
			},
		}, func() (int, error) {
			calls++
			return 0, want
		})
		if !errors.Is(err, want) || calls != 1 {
			t.Fatalf("err=%v calls=%d", err, calls)
		}
	})

	t.Run("honors Retry-After header", func(t *testing.T) {
		t.Parallel()
		h := http.Header{}
		h.Set("Retry-After", "4")
		var slept time.Duration
		calls := 0
		_, err := Do(context.Background(), RetryConfig{
			MaxAttempts: 2,
			BaseDelay:   time.Second,
			IsTransient: IsTransientRESTError,
			Sleep: func(_ context.Context, d time.Duration) error {
				slept = d
				return nil
			},
		}, func() (int, error) {
			calls++
			if calls == 1 {
				return 0, &api.HTTPError{StatusCode: http.StatusTooManyRequests, Headers: h}
			}
			return 1, nil
		})
		if err != nil || slept != 4*time.Second {
			t.Fatalf("err=%v slept=%v", err, slept)
		}
	})

	t.Run("clamps MaxAttempts below 1 to 1", func(t *testing.T) {
		t.Parallel()
		calls := 0
		_, err := Do(context.Background(), RetryConfig{
			MaxAttempts: 0,
			IsTransient: IsTransientRESTError,
		}, func() (int, error) {
			calls++
			return 0, &api.HTTPError{StatusCode: http.StatusInternalServerError}
		})
		if err == nil || calls != 1 {
			t.Fatalf("err=%v calls=%d, want 1 call", err, calls)
		}
	})
}

func TestIsTransientErrors(t *testing.T) {
	t.Parallel()

	rateLimitedHeaders := http.Header{}
	rateLimitedHeaders.Set("X-RateLimit-Remaining", "0")

	retryAfterHeaders := http.Header{}
	retryAfterHeaders.Set("Retry-After", "5")

	tests := []struct {
		name      string
		err       error
		transient bool
	}{
		{"nil", nil, false},
		{"generic error", errors.New("not found"), false},
		{"secondary rate limit string", errors.New("secondary rate limit exceeded"), true},
		{"rate limit exceeded string", errors.New("rate limit exceeded"), true},
		{"case insensitive", errors.New("Secondary Rate Limit"), true},
		{"HTTPError 429", &api.HTTPError{StatusCode: 429}, true},
		{"HTTPError 500", &api.HTTPError{StatusCode: 500}, true},
		{"HTTPError 503", &api.HTTPError{StatusCode: 503}, true},
		{"HTTPError 404", &api.HTTPError{StatusCode: 404}, false},
		{"HTTPError 403 plain", &api.HTTPError{StatusCode: 403}, false},
		{
			"HTTPError 403 with Retry-After",
			&api.HTTPError{StatusCode: 403, Headers: retryAfterHeaders},
			true,
		},
		{
			"HTTPError 403 with X-RateLimit-Remaining=0",
			&api.HTTPError{StatusCode: 403, Headers: rateLimitedHeaders},
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := IsTransientRESTError(tt.err); got != tt.transient {
				t.Fatalf("IsTransientRESTError(%v) = %v, want %v", tt.err, got, tt.transient)
			}
			if got := IsTransientGraphQLError(tt.err); got != tt.transient {
				t.Fatalf("IsTransientGraphQLError(%v) = %v, want %v", tt.err, got, tt.transient)
			}
		})
	}

	t.Run("GraphQLError rate limit item", func(t *testing.T) {
		t.Parallel()
		err := &api.GraphQLError{
			Errors: []api.GraphQLErrorItem{{Message: "secondary rate limit exceeded"}},
		}
		if !IsTransientGraphQLError(err) {
			t.Fatal("expected GraphQLError rate limit to be transient")
		}
		nonRL := &api.GraphQLError{
			Errors: []api.GraphQLErrorItem{{Message: "field does not exist"}},
		}
		if IsTransientGraphQLError(nonRL) {
			t.Fatal("expected GraphQLError non-rate-limit to not be transient")
		}
	})
}

func TestRetryAfterDelay(t *testing.T) {
	t.Parallel()

	t.Run("no header returns zero", func(t *testing.T) {
		t.Parallel()
		err := &api.HTTPError{StatusCode: 429, Headers: http.Header{}}
		if d := RetryAfterDelay(err); d != 0 {
			t.Fatalf("expected 0, got %v", d)
		}
	})
	t.Run("valid header returns duration", func(t *testing.T) {
		t.Parallel()
		h := http.Header{}
		h.Set("Retry-After", "5")
		err := &api.HTTPError{StatusCode: 429, Headers: h}
		if d := RetryAfterDelay(err); d != 5*time.Second {
			t.Fatalf("expected 5s, got %v", d)
		}
	})
	t.Run("non-http error returns zero", func(t *testing.T) {
		t.Parallel()
		if d := RetryAfterDelay(errors.New("some error")); d != 0 {
			t.Fatalf("expected 0, got %v", d)
		}
	})
}

func TestBackoffWithJitter(t *testing.T) {
	t.Parallel()

	base := time.Second
	tests := []struct {
		attempt int
		wantMin time.Duration
		wantMax time.Duration
	}{
		{attempt: 0, wantMin: 800 * time.Millisecond, wantMax: 1200 * time.Millisecond},
		{attempt: 1, wantMin: 1600 * time.Millisecond, wantMax: 2400 * time.Millisecond},
		{attempt: 4, wantMin: 12800 * time.Millisecond, wantMax: 19200 * time.Millisecond},
		{attempt: 10, wantMin: 24 * time.Second, wantMax: 36 * time.Second},
	}
	for _, tt := range tests {
		if d := BackoffWithJitter(base, tt.attempt); d < tt.wantMin || d >= tt.wantMax {
			t.Fatalf(
				"attempt %d: delay %v outside [%v, %v)",
				tt.attempt, d, tt.wantMin, tt.wantMax,
			)
		}
	}
}
