// Package input holds what the platform admin's operations are given.
package input

// TenantLister is the input of admin.TenantLister.ListTenants.
type TenantLister struct {
	// Token of the caller; empty when none was sent.
	Token string
	// Status keeps only that status; empty lists both.
	Status string `validate:"omitempty,oneof=active suspended"`
	// PageSize 0 means 50.
	PageSize int `validate:"gte=0,lte=100"`
	// PageToken of the previous page; empty for the first one.
	PageToken string `validate:"max=2048"`
}

// TenantViewer is the input of admin.TenantViewer.GetTenant.
type TenantViewer struct {
	// Token of the caller; empty when none was sent.
	Token    string
	TenantID string `validate:"required,uuid_rfc4122"`
}

// TenantCreator is the input of admin.TenantCreator.CreateTenant.
type TenantCreator struct {
	// Token of the caller; empty when none was sent.
	Token       string
	Name        string `validate:"required,max=200,excludesall=\x00"`
	AdminUserID string `validate:"required,uuid_rfc4122"`
}

// TenantRenamer is the input of admin.TenantRenamer.RenameTenant.
type TenantRenamer struct {
	// Token of the caller; empty when none was sent.
	Token    string
	TenantID string `validate:"required,uuid_rfc4122"`
	Name     string `validate:"required,max=200,excludesall=\x00"`
}

// TenantAssistantSetter is the input of
// admin.TenantAssistantSetter.SetTenantAssistant.
type TenantAssistantSetter struct {
	// Token of the caller; empty when none was sent.
	Token    string
	TenantID string `validate:"required,uuid_rfc4122"`
	Enabled  bool
}

// TenantSuspender is the input of admin.TenantSuspender.SuspendTenant.
type TenantSuspender struct {
	// Token of the caller; empty when none was sent.
	Token    string
	TenantID string `validate:"required,uuid_rfc4122"`
}

// TenantReactivator is the input of admin.TenantReactivator.ReactivateTenant.
type TenantReactivator struct {
	// Token of the caller; empty when none was sent.
	Token    string
	TenantID string `validate:"required,uuid_rfc4122"`
}

// TenantDeleter is the input of admin.TenantDeleter.DeleteTenant.
type TenantDeleter struct {
	// Token of the caller; empty when none was sent.
	Token    string
	TenantID string `validate:"required,uuid_rfc4122"`
	// ConfirmName must equal the name of the tenant.
	ConfirmName string `validate:"required,max=200,excludesall=\x00"`
}

// MemberLister is the input of admin.MemberLister.ListTenantMembers.
type MemberLister struct {
	// Token of the caller; empty when none was sent.
	Token    string
	TenantID string `validate:"required,uuid_rfc4122"`
	// PageSize 0 means 50.
	PageSize int `validate:"gte=0,lte=100"`
	// PageToken of the previous page; empty for the first one.
	PageToken string `validate:"max=2048"`
}
