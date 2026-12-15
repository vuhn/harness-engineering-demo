// Package admin holds the operations of the platform admin, as interfaces.
package admin

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
)

// TenantLister lists the tenants that are not deleted, ordered by name.
type TenantLister interface {
	ListTenants(ctx context.Context, in input.TenantLister) (*output.TenantLister, error)
}
