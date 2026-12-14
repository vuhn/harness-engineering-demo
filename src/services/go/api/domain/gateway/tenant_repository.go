package gateway

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/domain/model"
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
}
