package model

// TenantStatus is where a tenant is in its life.
type TenantStatus string

// The statuses of a tenant.
const (
	TenantActive    TenantStatus = "active"
	TenantSuspended TenantStatus = "suspended"
	TenantDeleted   TenantStatus = "deleted"
)

// Role is the role a member holds in a tenant.
type Role string

// The roles of a member.
const (
	RoleTenantAdmin Role = "tenant_admin"
	RoleMember      Role = "member"
	RoleCustom      Role = "custom"
)

// TenantAccess is what decides access to a tenant as a whole.
type TenantAccess struct {
	TenantID    string
	Status      TenantStatus
	AssistantOn bool
}

// MembershipKey identifies one membership.
type MembershipKey struct {
	TenantID string
	UserID   string
}

// Membership is one user's role in one tenant.
type Membership struct {
	TenantID string
	UserID   string
	Role     Role
}
