package model

import "time"

// Tenant is an organisation that uses the system.
type Tenant struct {
	ID        string
	Name      string
	Status    TenantStatus
	CreatedAt time.Time
}

// TenantCursor is a place in the list of tenants ordered by name, then ID. The
// zero value is before the first one.
type TenantCursor struct {
	Name string
	ID   string
}

// ListTenantsParams selects one page of tenants.
type ListTenantsParams struct {
	// Status keeps only that status; empty keeps every one not deleted.
	Status TenantStatus
	After  TenantCursor
	Limit  int
}

// ListUserTenantsParams selects one page of the active tenants of a user.
type ListUserTenantsParams struct {
	UserID string
	After  TenantCursor
	Limit  int
}

// MemberCounts are the numbers of members of one tenant.
type MemberCounts struct {
	// Admins hold the role tenant_admin.
	Admins int
	// Members are everyone, admins and custom roles included.
	Members int
}

// CreateTenantParams is a tenant to add with its first tenant_admin.
type CreateTenantParams struct {
	Name        string
	AdminUserID string
}

// SetAssistantParams switches the AI assistant of a tenant.
type SetAssistantParams struct {
	TenantID string
	Enabled  bool
	// ActorID is who switched it.
	ActorID string
}
