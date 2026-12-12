package model

import "errors"

// Domain errors. Handlers map them to the transport's status codes.
var (
	// ErrInvalidInput means the caller supplied input the business rejects.
	ErrInvalidInput = errors.New("invalid input")
	// ErrForbidden means the actor may not do the operation.
	ErrForbidden = errors.New("forbidden")
)
