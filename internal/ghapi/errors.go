package ghapi

import (
	"errors"
	"net/http"
	"strings"

	"github.com/cli/go-gh/v2/pkg/api"

	"github.com/maoyeedy/gh-extensions/internal/gherrors"
)

// NormalizeError converts api.HTTPError and api.GraphQLError responses into
// typed gherrors values when the status code or message indicates auth,
// not-found, or rate-limit failure. Other errors pass through unchanged.
func NormalizeError(err error, defaultResource string) error {
	if err == nil {
		return nil
	}

	if httpErr, ok := errors.AsType[*api.HTTPError](err); ok {
		switch httpErr.StatusCode {
		case http.StatusUnauthorized:
			return &gherrors.AuthError{Err: err}
		case http.StatusForbidden:
			delay := RetryAfterDelay(err)
			if delay > 0 || IsRateLimitHeaders(httpErr.Headers) ||
				strings.Contains(strings.ToLower(httpErr.Message), "rate limit") {
				return &gherrors.RateLimitError{
					Err:        err,
					RetryAfter: delay,
				}
			}
			return &gherrors.AuthError{Err: err}
		case http.StatusNotFound:
			return &gherrors.NotFoundError{Resource: defaultResource}
		case http.StatusTooManyRequests:
			return &gherrors.RateLimitError{
				Err:        err,
				RetryAfter: RetryAfterDelay(err),
			}
		}
	}

	if gqlErr, ok := errors.AsType[*api.GraphQLError](err); ok {
		for _, item := range gqlErr.Errors {
			lower := strings.ToLower(item.Message)
			if strings.Contains(lower, "unauthorized") ||
				strings.Contains(lower, "authentication") ||
				strings.Contains(lower, "bad credentials") {
				return &gherrors.AuthError{Err: err}
			}
			if strings.Contains(lower, "not found") {
				return &gherrors.NotFoundError{Resource: defaultResource}
			}
			if strings.Contains(lower, "rate limit") {
				return &gherrors.RateLimitError{Err: err}
			}
		}
	}

	return err
}
