package helper

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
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
	// Confirm checks again, inside a unit of work, that the caller Authorize
	// returned is still active and still holds the permission. A change of who
	// may act calls it once it holds its lock: the caller may have lost the
	// right while waiting. users is the unit of work's, so that no second
	// connection is taken while the lock is held.
	Confirm(ctx context.Context, users gateway.UserRepository, userID string, permission model.Permission,
		object model.Object) error
}
