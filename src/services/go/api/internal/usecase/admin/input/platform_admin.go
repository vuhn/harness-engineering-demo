package input

// PlatformAdminGranter is the input of admin.PlatformAdminGranter.GrantPlatformAdmin.
type PlatformAdminGranter struct {
	// Token of the caller; empty when none was sent.
	Token  string
	UserID string `validate:"required,uuid_rfc4122"`
}
