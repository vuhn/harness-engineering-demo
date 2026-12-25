package input

// TopFolderLister is the input of usecase.TopFolderLister.ListTopFolders.
type TopFolderLister struct {
	// Token of the caller; empty when none was sent.
	Token    string
	TenantID string `validate:"required,uuid_rfc4122"`
	// PageSize 0 means 50.
	PageSize int `validate:"gte=0,lte=100"`
	// PageToken of the previous page; empty for the first one. It holds a name of
	// 255 characters, which can take 6 bytes each before they are encoded.
	PageToken string `validate:"max=4096"`
}

// FolderChildrenLister is the input of
// usecase.FolderChildrenLister.ListFolderChildren.
type FolderChildrenLister struct {
	// Token of the caller; empty when none was sent.
	Token    string
	TenantID string `validate:"required,uuid_rfc4122"`
	FolderID string `validate:"required,uuid_rfc4122"`
	// PageSize 0 means 50.
	PageSize int `validate:"gte=0,lte=100"`
	// PageToken of the previous page; empty for the first one.
	PageToken string `validate:"max=4096"`
}

// FolderViewer is the input of usecase.FolderViewer.GetFolder.
type FolderViewer struct {
	// Token of the caller; empty when none was sent.
	Token    string
	TenantID string `validate:"required,uuid_rfc4122"`
	FolderID string `validate:"required,uuid_rfc4122"`
}
