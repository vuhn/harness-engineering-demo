package admin

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
)

// TenantDeleter soft-deletes a tenant.
type TenantDeleter interface {
	DeleteTenant(ctx context.Context, in input.TenantDeleter) error
}
