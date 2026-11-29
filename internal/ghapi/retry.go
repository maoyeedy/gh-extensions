// Package ghapi provides shared GitHub REST/GraphQL transport helpers:
// retry/backoff, error normalization, and Link header pagination.
package ghapi

import (
	"context"
	"errors"
	"math/rand/v2"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/cli/go-gh/v2/pkg/api"
)

// RetryConfig controls retry behavior for Do.
type RetryConfig struct {
	MaxAttempts int
	BaseDelay   time.Duration
	IsTransient func(error) bool
	Sleep       func(context.Context, time.Duration) error
}

// Do invokes fn up to cfg.MaxAttempts times (minimum 1), retrying when
// cfg.IsTransient returns true and honoring Retry-After headers before falling
// back to exponential backoff with jitter.
func Do[T any](ctx context.Context, cfg RetryConfig, fn func() (T, error)) (T, error) {
	var zero T
	var lastErr error
	attempts := max(1, cfg.MaxAttempts)
	sleep := cfg.Sleep
	if sleep == nil {
		sleep = SleepWithContext
	}
	for attempt := range attempts {
		if err := ctx.Err(); err != nil {
			return zero, err
		}
		val, err := fn()
		if err == nil {
			return val, nil
		}
		lastErr = err
		if cfg.IsTransient == nil || !cfg.IsTransient(err) {
			return zero, err
		}
		if attempt == attempts-1 {
			break
		}
		delay := RetryAfterDelay(err)
		if delay == 0 {
			delay = BackoffWithJitter(cfg.BaseDelay, attempt)
		}
		if err := sleep(ctx, delay); err != nil {
			return zero, err
		}
	}
	return zero, lastErr
}

// IsRateLimitHeaders reports whether GitHub rate-limit response headers
// indicate zero remaining quota.
func IsRateLimitHeaders(h http.Header) bool {
	if h == nil {
		return false
	}
	return h.Get("X-RateLimit-Remaining") == "0"
}

// IsTransientRESTError reports whether a REST error is safe to retry.
func IsTransientRESTError(err error) bool {
	if err == nil {
		return false
	}
	if httpErr, ok := errors.AsType[*api.HTTPError](err); ok {
		return httpErr.StatusCode == http.StatusTooManyRequests || httpErr.StatusCode >= 500 ||
			(httpErr.StatusCode == http.StatusForbidden && (RetryAfterDelay(err) > 0 ||
				IsRateLimitHeaders(httpErr.Headers) ||
				strings.Contains(strings.ToLower(httpErr.Message), "rate limit")))
	}
	lower := strings.ToLower(err.Error())
	return strings.Contains(lower, "secondary rate limit") ||
		strings.Contains(lower, "rate limit exceeded")
}

// IsTransientGraphQLError reports whether a GraphQL error is safe to retry.
func IsTransientGraphQLError(err error) bool {
	if err == nil {
		return false
	}
	if httpErr, ok := errors.AsType[*api.HTTPError](err); ok {
		return httpErr.StatusCode == http.StatusTooManyRequests || httpErr.StatusCode >= 500 ||
			(httpErr.StatusCode == http.StatusForbidden && (RetryAfterDelay(err) > 0 ||
				IsRateLimitHeaders(httpErr.Headers) ||
				strings.Contains(strings.ToLower(httpErr.Message), "rate limit")))
	}
	if gqlErr, ok := errors.AsType[*api.GraphQLError](err); ok {
		for _, item := range gqlErr.Errors {
			if strings.Contains(strings.ToLower(item.Message), "rate limit") {
				return true
			}
		}
	}
	lower := strings.ToLower(err.Error())
	return strings.Contains(lower, "secondary rate limit") ||
		strings.Contains(lower, "rate limit exceeded")
}

// RetryAfterDelay extracts the Retry-After header duration in seconds from an
// HTTPError, returning 0 if absent or invalid.
func RetryAfterDelay(err error) time.Duration {
	var httpErr *api.HTTPError
	if !errors.As(err, &httpErr) || httpErr.Headers == nil {
		return 0
	}
	val := httpErr.Headers.Get("Retry-After")
	if val == "" {
		return 0
	}
	secs, convErr := strconv.Atoi(val)
	if convErr != nil || secs <= 0 {
		return 0
	}
	return time.Duration(secs) * time.Second
}

// BackoffWithJitter computes exponential backoff capped at 30s with +/-20% jitter.
func BackoffWithJitter(base time.Duration, attempt int) time.Duration {
	delay := base
	for range attempt {
		delay *= 2
	}
	const maxDelay = 30 * time.Second
	if delay > maxDelay {
		delay = maxDelay
	}
	jitter := float64(delay) * (0.8 + 0.4*rand.Float64())
	return time.Duration(jitter)
}

// SleepWithContext waits for d or returns early if ctx is canceled.
func SleepWithContext(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
