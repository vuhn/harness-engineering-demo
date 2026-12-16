package admin

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
)

// UserReactivator lets a deactivated user sign in and act again.
type UserReactivator interface {
	ReactivateUser(ctx context.Context, in input.UserReactivator) (*output.UserReactivator, error)
}
