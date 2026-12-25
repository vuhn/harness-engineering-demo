package gateway

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
)

// TenantRepository reads and renames the stored tenants. A failure is returned as the store
// gave it.
type TenantRepository interface {
	// ListTenants returns the tenants that are not deleted after the cursor,
	// ordered by name ignoring case, then ID.
	ListTenants(ctx context.Context, params model.ListTenantsParams) ([]model.Tenant, error)
	// ListActiveTenantsOfUser returns the user's memberships in active tenants
	// after the cursor, ordered by tenant name ignoring case, then ID.
	ListActiveTenantsOfUser(ctx context.Context, params model.ListUserTenantsParams) ([]model.UserMembership, error)
	// CountMembers returns the counts by tenant ID. A tenant without members is
	// not in the map.
	CountMembers(ctx context.Context, tenantIDs []string) (map[string]model.MemberCounts, error)
	// FindTenant returns the tenant. No such tenant, or a deleted one, is nil
	// with no error.
	FindTenant(ctx context.Context, tenantID string) (*model.Tenant, error)
	// AssistantEnabled reports whether the AI assistant of the tenant is on. It
	// is off until switched on.
	AssistantEnabled(ctx context.Context, tenantID string) (bool, error)
	// RenameTenant sets the name and returns the tenant. No such tenant, or a
	// deleted one, is nil with no error.
	RenameTenant(ctx context.Context, tenantID, name string) (*model.Tenant, error)
}

// TenantStore is the tenants as one unit of work reads and changes them.
type TenantStore interface {
	TenantRepository
	// CreateTenant adds an active tenant with its hidden root item and its first
	// tenant_admin, and returns it.
	CreateTenant(ctx context.Context, params model.CreateTenantParams) (*model.Tenant, error)
	// SetStatus stores the status. Deleted also keeps when it was deleted.
	SetStatus(ctx context.Context, tenantID string, status model.TenantStatus) error
	// SetAssistant stores the switch of the AI assistant.
	SetAssistant(ctx context.Context, params model.SetAssistantParams) error
}
