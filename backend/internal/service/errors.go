package service

import "errors"

var (
	// ErrNotFound is returned when a requested resource does not exist.
	ErrNotFound = errors.New("not found")

	// ErrForbidden is returned when the caller lacks permission to access a resource.
	ErrForbidden = errors.New("forbidden")
)
