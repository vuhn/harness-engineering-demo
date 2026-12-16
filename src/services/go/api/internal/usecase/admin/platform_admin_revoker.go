package admin

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
)

// PlatformAdminRevoker takes the platform admin role from a user, but never from
// the last active one.
type PlatformAdminRevoker interface {
	RevokePlatformAdmin(ctx context.Context, in input.PlatformAdminRevoker) (*output.PlatformAdminRevoker, error)
}
