package repository

import "errors"

var (
	ErrUnknownError   = errors.New("database unknown error")
	ErrRecordNotFound = errors.New("record not found")
	ErrConstraint     = errors.New("integrity constraint violation")
)
