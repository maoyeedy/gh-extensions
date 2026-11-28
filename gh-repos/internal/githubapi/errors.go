package githubapi

import (
	"errors"
	"net/http"
	"strings"

	"github.com/cli/go-gh/v2/pkg/api"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
)

// normalizeError converts api.HTTPError responses into typed domain errors
// when the status code indicates auth, not-found, or rate-limit failure.
func normalizeError(err error) error {
	if err == nil {
		return nil
	}

	if httpErr, ok := errors.AsType[*api.HTTPError](err); ok {
		switch httpErr.StatusCode {
		case http.StatusUnauthorized:
			return &domain.AuthError{Err: err}
		case http.StatusForbidden:
			delay := retryAfterDelay(err)
			if delay > 0 || isRateLimitHeaders(httpErr.Headers) ||
				strings.Contains(strings.ToLower(httpErr.Message), "rate limit") {
				return &domain.RateLimitError{
					Err:        err,
					RetryAfter: delay,
				}
			}
			return &domain.AuthError{Err: err}
		case http.StatusNotFound:
			return &domain.NotFoundError{Resource: "repository"}
		case http.StatusTooManyRequests:
			return &domain.RateLimitError{
				Err:        err,
				RetryAfter: retryAfterDelay(err),
			}
		}
	}

	return err
}

func isRateLimitHeaders(h http.Header) bool {
	if h == nil {
		return false
	}
	return h.Get("X-RateLimit-Remaining") == "0"
}
