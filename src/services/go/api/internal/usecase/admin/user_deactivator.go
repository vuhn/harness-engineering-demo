package admin

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
)

// UserDeactivator denies a user everything, but never the last active platform
// admin.
type UserDeactivator interface {
	DeactivateUser(ctx context.Context, in input.UserDeactivator) (*output.UserDeactivator, error)
}
