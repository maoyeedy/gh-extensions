package githubapi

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

func isTransientGraphQLError(err error) bool {
	if err == nil {
		return false
	}
	if httpErr, ok := errors.AsType[*api.HTTPError](err); ok {
		return httpErr.StatusCode == http.StatusTooManyRequests || httpErr.StatusCode >= 500 ||
			(httpErr.StatusCode == http.StatusForbidden && retryAfterDelay(err) > 0)
	}
	if gqlErr, ok := errors.AsType[*api.GraphQLError](err); ok {
		for _, item := range gqlErr.Errors {
			lower := strings.ToLower(item.Message)
			if strings.Contains(lower, "rate limit") {
				return true
			}
		}
	}
	lower := strings.ToLower(err.Error())
	return strings.Contains(lower, "secondary rate limit") ||
		strings.Contains(lower, "rate limit exceeded")
}

// retryAfterDelay extracts the Retry-After header value from an HTTPError, if present.
// Returns 0 when not available.
func retryAfterDelay(err error) time.Duration {
	var httpErr *api.HTTPError
	if !errors.As(err, &httpErr) || httpErr.Headers == nil {
		return 0
	}
	val := httpErr.Headers.Get("Retry-After")
	if val == "" {
		return 0
	}
	secs, err := strconv.Atoi(val)
	if err != nil || secs <= 0 {
		return 0
	}
	return time.Duration(secs) * time.Second
}

func backoffWithJitter(base time.Duration, attempt int) time.Duration {
	delay := base
	for range attempt {
		delay *= 2
	}
	const cap = 30 * time.Second
	if delay > cap {
		delay = cap
	}
	// +/-20% jitter
	jitter := float64(delay) * (0.8 + 0.4*rand.Float64())
	return time.Duration(jitter)
}

func sleepWithContext(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
