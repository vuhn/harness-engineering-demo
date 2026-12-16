// Package output holds what the platform admin's operations return.
package output

import "time"

// Tenant is a tenant as the platform admin sees it.
type Tenant struct {
	ID               string
	Name             string
	Status           string
	TenantAdminCount int
	MemberCount      int
	CreatedAt        time.Time
}

// TenantLister is the output of admin.TenantLister.ListTenants.
type TenantLister struct {
	Tenants []Tenant
	// NextPageToken is empty on the last page.
	NextPageToken string
}

// TenantViewer is the output of admin.TenantViewer.GetTenant.
type TenantViewer struct {
	Tenant
	AssistantEnabled bool
}

// TenantCreator is the output of admin.TenantCreator.CreateTenant.
type TenantCreator struct {
	Tenant
}

// TenantRenamer is the output of admin.TenantRenamer.RenameTenant.
type TenantRenamer struct {
	Tenant
}

// TenantAssistantSetter is the output of
// admin.TenantAssistantSetter.SetTenantAssistant.
type TenantAssistantSetter struct {
	Tenant
}

// TenantSuspender is the output of admin.TenantSuspender.SuspendTenant.
type TenantSuspender struct {
	Tenant
}

// TenantReactivator is the output of admin.TenantReactivator.ReactivateTenant.
type TenantReactivator struct {
	Tenant
}
