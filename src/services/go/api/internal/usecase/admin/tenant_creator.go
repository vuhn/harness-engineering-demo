package admin

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
)

// TenantCreator creates a tenant with its first tenant_admin.
type TenantCreator interface {
	CreateTenant(ctx context.Context, in input.TenantCreator) (*output.TenantCreator, error)
}
