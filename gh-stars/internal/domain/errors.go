package domain

import "github.com/maoyeedy/gh-extensions/internal/gherrors"

var (
	ErrAuth        = gherrors.ErrAuth
	ErrNotFound    = gherrors.ErrNotFound
	ErrRateLimited = gherrors.ErrRateLimited
)

type (
	AuthError      = gherrors.AuthError
	NotFoundError  = gherrors.NotFoundError
	RateLimitError = gherrors.RateLimitError
)
