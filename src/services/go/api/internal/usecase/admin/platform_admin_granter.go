package admin

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
)

// PlatformAdminGranter makes an active user a platform admin.
type PlatformAdminGranter interface {
	GrantPlatformAdmin(ctx context.Context, in input.PlatformAdminGranter) (*output.PlatformAdminGranter, error)
}
