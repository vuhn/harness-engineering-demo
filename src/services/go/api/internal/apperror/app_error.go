// Package apperror defines the errors the api service answers with. An AppError
// knows its own gRPC status, so this package is the one place outside the
// handlers that the business layer uses which imports gRPC
// (docs/harness/layer-structure.md, "Application errors").
package apperror

import (
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Domain is the ErrorInfo domain of the codes of this service.
const Domain = "api"

// Kind is the category of an error. It decides the gRPC status.
type Kind int

// The kinds, one per status of docs/service-contracts.md "Error model".
const (
	KindInternal Kind = iota // the zero value: an unclassified error is internal
	KindInvalidInput
	KindFailedPrecondition
	KindUnauthenticated
	KindPermissionDenied
	KindNotFound
	KindAlreadyExists
	KindConflict
	KindTooManyAttempts
	KindUnavailable
)

var grpcCodes = map[Kind]codes.Code{
	KindInternal:           codes.Internal,
	KindInvalidInput:       codes.InvalidArgument,
	KindFailedPrecondition: codes.FailedPrecondition,
	KindUnauthenticated:    codes.Unauthenticated,
	KindPermissionDenied:   codes.PermissionDenied,
	KindNotFound:           codes.NotFound,
	KindAlreadyExists:      codes.AlreadyExists,
	KindConflict:           codes.Aborted,
	KindTooManyAttempts:    codes.ResourceExhausted,
	KindUnavailable:        codes.Unavailable,
}

// AppError is an error the service answers a caller with. It is immutable: the
// With methods return a copy.
type AppError struct {
	kind    Kind
	code    string    // the business error code the client acts on
	message string    // friendly English, safe to show; may be empty
	cause   error     // for logs only, never sent
	stack   []uintptr // where the cause was added
}

// New builds an error. code is a lower_snake_case key that does not change once
// clients read it.
func New(kind Kind, code string) *AppError { return &AppError{kind: kind, code: code} }

// WithMessage returns a copy with a message that is safe to show to the caller.
func (e *AppError) WithMessage(message string) *AppError {
	c := *e
	c.message = message
	return &c
}

// WithCause returns a copy that keeps cause, and the stack of this call, for
// the logs.
func (e *AppError) WithCause(cause error) *AppError {
	c := *e
	c.cause = cause
	c.stack = callers()
	return &c
}

// Error implements error. It is the text for logs, with the cause.
func (e *AppError) Error() string {
	text := e.code
	if e.message != "" {
		text += ": " + e.message
	}
	if e.cause != nil {
		text += ": " + e.cause.Error()
	}
	return text
}

// Unwrap returns the cause.
func (e *AppError) Unwrap() error { return e.cause }

// Is reports whether target is the same error, whatever its message and cause.
func (e *AppError) Is(target error) bool {
	t, ok := target.(*AppError)
	return ok && t.kind == e.kind && t.code == e.code
}

// GRPCStatus is what the caller receives: the status of the kind, the message
// and the code in an ErrorInfo detail. The cause is not part of it.
//
// gRPC replaces the message with the whole error text when an error with this
// method is wrapped, so the server's error interceptor unwraps before it answers.
func (e *AppError) GRPCStatus() *status.Status {
	code, ok := grpcCodes[e.kind]
	if !ok {
		code = codes.Internal
	}
	st := status.New(code, e.message)
	detailed, err := st.WithDetails(&errdetails.ErrorInfo{Reason: e.code, Domain: Domain})
	if err != nil {
		return st
	}
	return detailed
}
