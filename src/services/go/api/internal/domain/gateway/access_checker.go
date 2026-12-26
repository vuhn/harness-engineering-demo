package gateway

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
)

// AccessChecker says who can do what, as of the latest change.
type AccessChecker interface {
	// Check reports whether the user holds the permission on the object. A
	// failure is returned as the store gave it.
	Check(ctx context.Context, userID string, permission model.Permission, object model.Object) (bool, error)
	// BatchCheck answers many checks of one user, in their order. It fails as a
	// whole when one of them could not be answered.
	BatchCheck(ctx context.Context, userID string, checks []model.AccessCheck) ([]bool, error)
}
