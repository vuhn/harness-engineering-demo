package admin

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
)

// UserEditor changes the display name of a user.
type UserEditor interface {
	EditUser(ctx context.Context, in input.UserEditor) (*output.UserEditor, error)
}
