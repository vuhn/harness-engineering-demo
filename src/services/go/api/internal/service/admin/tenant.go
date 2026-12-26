package admin

import (
	"context"
	"fmt"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/service/helper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
	usecasehelper "github.com/vuhn/harness-engineering-demo/api/internal/usecase/helper"
)

// lockTenant is what a change of one tenant's access holds.
func lockTenant(tenantID string) model.Locks {
	return model.Locks{Access: model.AccessLockShared, TenantID: tenantID}
}

// findTenant returns the tenant; an unknown or deleted one is apperror.ErrNotFound.
func findTenant(ctx context.Context, tenants gateway.TenantRepository, tenantID string) (*model.Tenant, error) {
	tenant, err := tenants.FindTenant(ctx, tenantID)
	if err != nil {
		return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("find tenant: %w", err))
	}
	if tenant == nil {
		return nil, apperror.ErrNotFound
	}
	return tenant, nil
}

// activeTuple is the tuple a tenant has while it is active.
func activeTuple(tenantID string) []model.AccessTuple {
	return helper.TenantTuples(model.TenantAccess{TenantID: tenantID, Status: model.TenantActive})
}

// switchStatus suspends or reactivates a tenant and answers it as it then is. Its
// tuple is sent even when the status does not change, which repairs what a failed
// commit left.
func switchStatus(ctx context.Context, guard usecasehelper.AccessWriteGuard, tenantID string,
	status model.TenantStatus) (*output.Tenant, error) {
	var out output.Tenant
	err := guard.Write(ctx, lockTenant(tenantID), func(ctx context.Context, repos gateway.Repositories) (*model.AccessChange, error) {
		tenant, err := findTenant(ctx, repos.Tenants, tenantID)
		if err != nil {
			return nil, err
		}
		if err := repos.Tenants.SetStatus(ctx, tenant.ID, status); err != nil {
			return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("set tenant status: %w", err))
		}
		tenant.Status = status
		tenant, counts, err := countedTenant(ctx, repos.Tenants, *tenant)
		if err != nil {
			return nil, err
		}
		out = toTenant(*tenant, *counts)
		if status == model.TenantActive {
			return &model.AccessChange{Writes: activeTuple(tenant.ID)}, nil
		}
		return &model.AccessChange{Deletes: activeTuple(tenant.ID)}, nil
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// countedTenant is the tenant with its member counts.
func countedTenant(ctx context.Context, tenants gateway.TenantRepository, tenant model.Tenant) (*model.Tenant, *model.MemberCounts, error) {
	counts, err := tenants.CountMembers(ctx, []string{tenant.ID})
	if err != nil {
		return nil, nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("count members: %w", err))
	}
	c := counts[tenant.ID]
	return &tenant, &c, nil
}

func toTenant(t model.Tenant, counts model.MemberCounts) output.Tenant {
	return output.Tenant{
		ID:               t.ID,
		Name:             t.Name,
		Status:           string(t.Status),
		TenantAdminCount: counts.Admins,
		MemberCount:      counts.Members,
		CreatedAt:        t.CreatedAt,
	}
}
