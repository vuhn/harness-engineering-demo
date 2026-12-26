package model

import "time"

// ItemKind tells folders and documents apart. The hidden root of a tenant is
// neither, so no operation ever finds it.
type ItemKind string

// The kinds of an item.
const (
	ItemFolder   ItemKind = "folder"
	ItemDocument ItemKind = "document"
)

// ItemKey names one item of one tenant.
type ItemKey struct {
	TenantID string
	ID       string
	Kind     ItemKind
}

// Item is a folder or document that is not deleted.
type Item struct {
	ID       string
	TenantID string
	Kind     ItemKind
	Name     string
	// ContentType and SizeBytes are empty for a folder.
	ContentType string
	SizeBytes   int64
	OwnerID     string
	OwnerName   string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// AuthorizedItem is an item and the caller who may act on it.
type AuthorizedItem struct {
	CallerID string
	Item     Item
}

// ItemAccess is what decides access to an item.
type ItemAccess struct {
	TenantID string
	ID       string
	Kind     ItemKind
	// ParentID is the folder it is in; empty at the top level.
	ParentID string
	OwnerID  string
}

// ItemCursor is a place in a list of items ordered by kind, name, then ID. The
// zero value is before the first one.
type ItemCursor struct {
	Kind ItemKind
	Name string
	ID   string
}

// ListItemsParams selects items directly inside one folder.
type ListItemsParams struct {
	TenantID string
	// FolderID is empty for the top level.
	FolderID string
	// OwnerID keeps only the items of that user. It narrows what is read and
	// decides nothing: every item is checked after.
	OwnerID string
	After   ItemCursor
	Limit   int
}

// ListVisibleItemsParams selects one page of what a user may view directly
// inside one folder.
type ListVisibleItemsParams struct {
	CallerID string
	TenantID string
	// FolderID is empty for the top level.
	FolderID string
	// PageSize 0 is the default one.
	PageSize  int
	PageToken string
}

// ItemPage is one page of items.
type ItemPage struct {
	Items []Item
	// NextPageToken is empty on the last page.
	NextPageToken string
}

// MaxItemLevel is the deepest level of an item. The hidden root is level 0 and a
// top-level folder level 1.
const MaxItemLevel = 32

// ItemPlace is where an item is in the tree of its tenant.
type ItemPlace struct {
	// ParentID is the folder it is in; empty at the top level.
	ParentID string
	Level    int
	// Height is how many levels are below it, deleted items included: they move
	// with it.
	Height int
}

// CreateFolderParams is a folder to add.
type CreateFolderParams struct {
	TenantID string
	// ParentID is empty for the top level.
	ParentID string
	Name     string
	OwnerID  string
}

// MoveItemParams puts an item with everything inside into another folder.
type MoveItemParams struct {
	TenantID string
	ItemID   string
	// DestinationID is empty for the top level.
	DestinationID string
}
