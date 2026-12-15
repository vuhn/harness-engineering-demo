package admin

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/usecase/admin/output"
)

// UserLister lists and searches the users, ordered by username.
type UserLister interface {
	ListUsers(ctx context.Context, in input.UserLister) (*output.UserLister, error)
}
