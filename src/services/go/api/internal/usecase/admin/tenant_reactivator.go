package admin

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
)

// TenantReactivator makes a suspended tenant active again.
type TenantReactivator interface {
	ReactivateTenant(ctx context.Context, in input.TenantReactivator) (*output.TenantReactivator, error)
}
