package admin

import (
	"context"
	"fmt"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
)

// lockTenant is what a change of one tenant's access holds.
func lockTenant(tenantID string) model.Locks {
	return model.Locks{Access: model.AccessLockShared, TenantID: tenantID}
}

// findTenant returns the tenant; an unknown or deleted one is apperror.ErrNotFound.
func findTenant(ctx context.Context, tenants gateway.TenantRepository, tenantID string) (*model.Tenant, error) {
	tenant, err := tenants.FindTenant(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("find tenant: %w", err)
	}
	if tenant == nil {
		return nil, apperror.ErrNotFound
	}
	return tenant, nil
}

// countedTenant is the tenant with its member counts.
func countedTenant(ctx context.Context, tenants gateway.TenantRepository, tenant model.Tenant) (*model.Tenant, model.MemberCounts, error) {
	counts, err := tenants.CountMembers(ctx, []string{tenant.ID})
	if err != nil {
		return nil, model.MemberCounts{}, fmt.Errorf("count members: %w", err)
	}
	return &tenant, counts[tenant.ID], nil
}
