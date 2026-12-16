package admin

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
)

// TenantSuspender suspends a tenant: every tenant permission in it is denied.
type TenantSuspender interface {
	SuspendTenant(ctx context.Context, in input.TenantSuspender) (*output.TenantSuspender, error)
}
