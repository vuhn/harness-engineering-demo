package input

// MemberAdder is the input of admin.MemberAdder.AddMember.
type MemberAdder struct {
	// Token of the caller; empty when none was sent.
	Token    string
	TenantID string `validate:"required,uuid_rfc4122"`
	UserID   string `validate:"required,uuid_rfc4122"`
	// Role is a built-in one: a custom role is never assigned here.
	Role string `validate:"required,oneof=tenant_admin member"`
}

// MemberRoleChanger is the input of admin.MemberRoleChanger.ChangeMemberRole.
type MemberRoleChanger struct {
	// Token of the caller; empty when none was sent.
	Token    string
	TenantID string `validate:"required,uuid_rfc4122"`
	UserID   string `validate:"required,uuid_rfc4122"`
	Role     string `validate:"required,oneof=tenant_admin member"`
}

// MemberRemover is the input of admin.MemberRemover.RemoveMember.
type MemberRemover struct {
	// Token of the caller; empty when none was sent.
	Token    string
	TenantID string `validate:"required,uuid_rfc4122"`
	UserID   string `validate:"required,uuid_rfc4122"`
}
