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

// ObjectType is a kind of thing access is granted on.
type ObjectType string

// The object types of the access model (openfga/model.fga).
const (
	ObjectPlatform ObjectType = "platform"
	ObjectTenant   ObjectType = "tenant"
	ObjectFolder   ObjectType = "folder"
	ObjectDocument ObjectType = "document"
)

// PlatformID is the ID of the single platform object.
const PlatformID = "main"

// PlatformObject is that object, on which the platform permissions are checked.
var PlatformObject = Object{Type: ObjectPlatform, ID: PlatformID}

// Object is one thing access is granted on.
type Object struct {
	Type ObjectType
	ID   string
}

// Relation is what a tuple says about its subject and object.
type Relation string

// The relations that are stored. Permissions are computed from them.
const (
	RelationPlatformAdmin Relation = "platform_admin"
	RelationTenantAdmin   Relation = "tenant_admin"
	RelationMember        Relation = "member"
	RelationActive        Relation = "active"
	RelationAssistantOn   Relation = "assistant_on"
	// what an item belongs to: its tenant, the folder it is in and its creator
	RelationTenant Relation = "tenant"
	RelationParent Relation = "parent"
	RelationOwner  Relation = "owner"
)

// AccessTuple states one relation of one user, of every user or of another
// object to an object.
type AccessTuple struct {
	UserID string
	// EveryUser is set instead of UserID for a switch of the object itself.
	EveryUser bool
	// Subject is set instead of UserID for a link between two objects.
	Subject  Object
	Relation Relation
	Object   Object
}

// AccessCheck asks whether a user holds a permission on an object.
type AccessCheck struct {
	Permission Permission
	Object     Object
}

// AccessChange is a set of tuples to add and to remove.
type AccessChange struct {
	Writes  []AccessTuple
	Deletes []AccessTuple
}
