package vote_service

import "errors"

var (
	ErrRecordNotFound = errors.New("record not found")
	ErrUnknownError   = errors.New("unknown error")
	ErrConstraint     = errors.New("integrity constraint violation")
)
