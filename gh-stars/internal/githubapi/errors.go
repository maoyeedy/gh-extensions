package githubapi

import (
	"errors"
	"net/http"
	"strings"

	"github.com/cli/go-gh/v2/pkg/api"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
)

// normalizeError inspects api.HTTPError and api.GraphQLError values and wraps
// them into typed domain errors when the status code or message indicates an
// auth, not-found, or rate-limit condition. Other errors pass through unchanged.
func normalizeError(err error) error {
	if err == nil {
		return nil
	}

	if httpErr, ok := errors.AsType[*api.HTTPError](err); ok {
		switch httpErr.StatusCode {
		case http.StatusUnauthorized, http.StatusForbidden:
			if httpErr.StatusCode == http.StatusForbidden {
				if delay := retryAfterDelay(err); delay > 0 {
					return &domain.RateLimitError{
						Err:        err,
						RetryAfter: delay,
					}
				}
			}
			return &domain.AuthError{Err: err}
		case http.StatusNotFound:
			return &domain.NotFoundError{Resource: "GitHub resource"}
		case http.StatusTooManyRequests:
			return &domain.RateLimitError{
				Err:        err,
				RetryAfter: retryAfterDelay(err),
			}
		}
	}

	if gqlErr, ok := errors.AsType[*api.GraphQLError](err); ok {
		for _, item := range gqlErr.Errors {
			lower := strings.ToLower(item.Message)
			if strings.Contains(lower, "unauthorized") ||
				strings.Contains(lower, "authentication") ||
				strings.Contains(lower, "bad credentials") {
				return &domain.AuthError{Err: err}
			}
			if strings.Contains(lower, "not found") {
				return &domain.NotFoundError{Resource: "GitHub resource"}
			}
			if strings.Contains(lower, "rate limit") {
				return &domain.RateLimitError{Err: err}
			}
		}
	}

	return err
}
