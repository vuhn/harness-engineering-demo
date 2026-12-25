package input

// MyTenantLister is the input of usecase.MyTenantLister.ListMyTenants.
type MyTenantLister struct {
	// Token of the caller; empty when none was sent.
	Token string
	// PageSize 0 means 50.
	PageSize int `validate:"gte=0,lte=100"`
	// PageToken of the previous page; empty for the first one.
	PageToken string `validate:"max=2048"`
}
