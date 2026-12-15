package gateway

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
)

// TenantRepository reads the stored tenants. A failure is returned as the store
// gave it.
type TenantRepository interface {
	// ListTenants returns the tenants that are not deleted after the cursor,
	// ordered by name ignoring case, then ID.
	ListTenants(ctx context.Context, params model.ListTenantsParams) ([]model.Tenant, error)
	// CountMembers returns the counts by tenant ID. A tenant without members is
	// not in the map.
	CountMembers(ctx context.Context, tenantIDs []string) (map[string]model.MemberCounts, error)
	// FindTenant returns the tenant. No such tenant, or a deleted one, is nil
	// with no error.
	FindTenant(ctx context.Context, tenantID string) (*model.Tenant, error)
	// AssistantEnabled reports whether the AI assistant of the tenant is on. It
	// is off until switched on.
	AssistantEnabled(ctx context.Context, tenantID string) (bool, error)
}
