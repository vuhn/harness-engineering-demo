package helper

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
)

// Authorizer identifies the caller and checks a permission, in one step, so that
// no operation learns who calls without also being checked. Every operation
// behind an RPC except sign-in calls it first.
type Authorizer interface {
	// Authorize returns the ID of the caller when the token is of an active user
	// who holds the permission on the object. Otherwise it returns an error:
	// apperror.ErrUnauthenticated, ErrPermissionDenied, or ErrUnavailable when
	// that could not be found out (fail closed).
	Authorize(ctx context.Context, token string, permission model.Permission, object model.Object) (string, error)
}
