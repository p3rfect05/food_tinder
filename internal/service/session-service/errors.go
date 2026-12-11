package session_service

import "errors"

var (
	ErrNotAuthenticated = errors.New("not authenticated")
	ErrUnknownError     = errors.New("unknown error")
	ErrConstraint       = errors.New("integrity constraint violation")
)
