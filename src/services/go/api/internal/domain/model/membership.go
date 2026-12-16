package model

// Member is a user in a tenant.
type Member struct {
	UserID      string
	Username    string
	DisplayName string
	UserStatus  UserStatus
	Role        Role
}

// ListMembersParams selects one page of the members of a tenant.
type ListMembersParams struct {
	TenantID string
	// AfterUsername is where the page starts, ignoring case; empty is the
	// beginning.
	AfterUsername string
	Limit         int
}
