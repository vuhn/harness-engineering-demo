package usecase

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
)

// MyTenantLister lists the active tenants the caller is a member of, ordered by
// name. It needs an active user and no permission.
type MyTenantLister interface {
	ListMyTenants(ctx context.Context, in input.MyTenantLister) (*output.MyTenantLister, error)
}
