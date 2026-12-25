package output

import "time"

// Item is a folder or document in a list.
type Item struct {
	ID string
	// Kind is "folder" or "document".
	Kind        string
	Name        string
	ContentType string
	SizeBytes   int64
	UpdatedAt   time.Time
}

// ItemAncestor is a folder above an item.
type ItemAncestor struct {
	ID   string
	Name string
}

// Folder is one folder as the caller sees it.
type Folder struct {
	ID        string
	Name      string
	OwnerID   string
	OwnerName string
	CreatedAt time.Time
	UpdatedAt time.Time
	// Ancestors are the folders above that the caller may view, the top one first.
	Ancestors []ItemAncestor
	// AllowedActions are what the caller may do: "create", "edit", "move", "delete".
	AllowedActions []string
}

// TopFolderLister is the output of usecase.TopFolderLister.ListTopFolders.
type TopFolderLister struct {
	Items []Item
	// NextPageToken is empty on the last page.
	NextPageToken string
}

// FolderChildrenLister is the output of
// usecase.FolderChildrenLister.ListFolderChildren.
type FolderChildrenLister struct {
	Items []Item
	// NextPageToken is empty on the last page.
	NextPageToken string
}

// FolderViewer is the output of usecase.FolderViewer.GetFolder.
type FolderViewer struct {
	Folder Folder
}

// FolderCreator is the output of usecase.FolderCreator.CreateFolder.
type FolderCreator struct {
	Folder Folder
}

// FolderRenamer is the output of usecase.FolderRenamer.RenameFolder.
type FolderRenamer struct {
	Folder Folder
}

// FolderMover is the output of usecase.FolderMover.MoveFolder.
type FolderMover struct {
	Folder Folder
}
