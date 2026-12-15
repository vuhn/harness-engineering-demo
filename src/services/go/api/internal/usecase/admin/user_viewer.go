package admin

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
)

// UserViewer returns one user with the tenants they belong to.
type UserViewer interface {
	GetUser(ctx context.Context, in input.UserViewer) (*output.UserViewer, error)
}
