// Package helper holds helpers shared by the gRPC handlers.
package helper

import (
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/vuhn/harness-engineering-demo/api/domain/model"
)

// ToStatus maps a domain error to a gRPC status error. Unknown errors become
// Internal without leaking their text.
func ToStatus(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, model.ErrInvalidInput):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, model.ErrForbidden):
		return status.Error(codes.PermissionDenied, "permission denied")
	case errors.Is(err, model.ErrUnauthenticated):
		return status.Error(codes.Unauthenticated, "unauthenticated")
	case errors.Is(err, model.ErrTooManyAttempts):
		return status.Error(codes.ResourceExhausted, "too many attempts")
	case errors.Is(err, model.ErrUnavailable):
		return status.Error(codes.Unavailable, "unavailable")
	default:
		return status.Error(codes.Internal, "internal error")
	}
}
