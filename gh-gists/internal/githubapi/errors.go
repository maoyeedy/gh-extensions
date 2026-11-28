package githubapi

import (
	"errors"
	"strings"

	"github.com/cli/go-gh/v2/pkg/api"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
)

// normalizeError converts api.HTTPError responses into typed domain errors
// when the status code indicates auth, not-found, or rate-limit failure.
func normalizeError(err error) error {
	if err == nil {
		return nil
	}

	var httpErr *api.HTTPError
	if errors.As(err, &httpErr) {
		switch httpErr.StatusCode {
		case 401:
			return &domain.AuthError{Err: err}
		case 403:
			delay := retryAfterDelay(err)
			if delay > 0 || strings.Contains(strings.ToLower(httpErr.Message), "rate limit") {
				return &domain.RateLimitError{
					Err:        err,
					RetryAfter: delay,
				}
			}
			return &domain.AuthError{Err: err}
		case 404:
			return &domain.NotFoundError{Resource: "gist"}
		case 429:
			return &domain.RateLimitError{
				Err:        err,
				RetryAfter: retryAfterDelay(err),
			}
		}
	}

	return err
}
