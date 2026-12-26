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

// FolderCreator is the input of usecase.FolderCreator.CreateFolder.
type FolderCreator struct {
	// Token of the caller; empty when none was sent.
	Token    string
	TenantID string `validate:"required,uuid_rfc4122"`
	// ParentID is empty for the top level.
	ParentID string `validate:"omitempty,uuid_rfc4122"`
	Name     string `validate:"required,max=255,excludesall=\x00"`
}

// FolderRenamer is the input of usecase.FolderRenamer.RenameFolder.
type FolderRenamer struct {
	// Token of the caller; empty when none was sent.
	Token    string
	TenantID string `validate:"required,uuid_rfc4122"`
	FolderID string `validate:"required,uuid_rfc4122"`
	Name     string `validate:"required,max=255,excludesall=\x00"`
}

// FolderMover is the input of usecase.FolderMover.MoveFolder.
type FolderMover struct {
	// Token of the caller; empty when none was sent.
	Token    string
	TenantID string `validate:"required,uuid_rfc4122"`
	FolderID string `validate:"required,uuid_rfc4122"`
	// DestinationID is empty for the top level.
	DestinationID string `validate:"omitempty,uuid_rfc4122"`
}

// FolderDeleter is the input of usecase.FolderDeleter.DeleteFolder.
type FolderDeleter struct {
	// Token of the caller; empty when none was sent.
	Token    string
	TenantID string `validate:"required,uuid_rfc4122"`
	FolderID string `validate:"required,uuid_rfc4122"`
}
