package output

// MyTenant is a tenant as one of its members sees it.
type MyTenant struct {
	ID   string
	Name string
	// Role of the caller in it: tenant_admin, member or custom.
	Role string
}

// MyTenantLister is the output of usecase.MyTenantLister.ListMyTenants.
type MyTenantLister struct {
	Tenants []MyTenant
	// NextPageToken is empty on the last page.
	NextPageToken string
}
