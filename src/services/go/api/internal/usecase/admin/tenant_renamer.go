package admin

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
)

// TenantRenamer changes the name of a tenant.
type TenantRenamer interface {
	RenameTenant(ctx context.Context, in input.TenantRenamer) (*output.TenantRenamer, error)
}
