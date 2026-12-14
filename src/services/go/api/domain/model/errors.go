package model

import "errors"

// Domain errors. Handlers map them to the transport's status codes.
var (
	// ErrInvalidInput means the caller supplied input the business rejects.
	ErrInvalidInput = errors.New("invalid input")
	// ErrForbidden means the actor may not do the operation.
	ErrForbidden = errors.New("forbidden")
)

// Errors about stored data and the systems that hold it.
var (
	// ErrNotFound means the record asked for does not exist.
	ErrNotFound = errors.New("not found")
	// ErrUnavailable means a system the operation needs failed or could not be reached.
	ErrUnavailable = errors.New("unavailable")
)

// Errors about who the caller is.
var (
	// ErrUnauthenticated means the caller could not be identified.
	ErrUnauthenticated = errors.New("unauthenticated")
	// ErrTooManyAttempts means the caller must wait before trying again.
	ErrTooManyAttempts = errors.New("too many attempts")
)
