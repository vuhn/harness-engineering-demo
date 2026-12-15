package admin

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/usecase/admin/output"
)

// UserCreator creates a user with an initial password.
type UserCreator interface {
	CreateUser(ctx context.Context, in input.UserCreator) (*output.UserCreator, error)
}
