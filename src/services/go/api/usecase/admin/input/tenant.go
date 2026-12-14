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
