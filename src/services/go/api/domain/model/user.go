package model

import "time"

// UserStatus says whether a user may use the system.
type UserStatus string

// The statuses of a user.
const (
	UserActive      UserStatus = "active"
	UserDeactivated UserStatus = "deactivated"
)

// User is a person who signs in. A read fills only what its caller needs.
type User struct {
	ID            string
	Username      string
	DisplayName   string
	PasswordHash  string
	Status        UserStatus
	PlatformAdmin bool
	CreatedAt     time.Time
}

// ListUsersParams selects one page of users.
type ListUsersParams struct {
	// Query keeps the users whose username or display name contains it,
	// ignoring case; empty keeps every one.
	Query string
	// PlatformAdmin keeps only the platform admins (true) or only the others
	// (false); nil keeps both.
	PlatformAdmin *bool
	// AfterUsername is where the page starts, ignoring case; empty is the
	// beginning.
	AfterUsername string
	Limit         int
}

// UserMembership is one tenant a user belongs to.
type UserMembership struct {
	TenantID     string
	TenantName   string
	TenantStatus TenantStatus
	Role         Role
}

// CreateUserParams is a user to add.
type CreateUserParams struct {
	Username     string
	DisplayName  string
	PasswordHash string
}
