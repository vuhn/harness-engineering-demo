package gateway

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
)

// ItemRepository reads and renames the stored folders and documents. It never returns a
// deleted item or the hidden root of a tenant. A failure is returned as the
// store gave it.
type ItemRepository interface {
	// FindItem returns the item. No such item, one of another tenant or of
	// another kind is nil with no error.
	FindItem(ctx context.Context, key model.ItemKey) (*model.Item, error)
	// ListItems returns the owner's items directly inside a folder, or at the top
	// level, after the cursor: folders first, then documents, by name, then ID.
	ListItems(ctx context.Context, params model.ListItemsParams) ([]model.Item, error)
	// ListAncestors returns the folders above the item, the top one first.
	ListAncestors(ctx context.Context, tenantID, itemID string) ([]model.Item, error)
	// RenameItem sets the name and returns the item. No such item is nil with no
	// error.
	RenameItem(ctx context.Context, key model.ItemKey, name string) (*model.Item, error)
}

// ItemStore is the items as one unit of work reads and changes them. The tree is
// changed only while the unit of work holds the lock of the tenant.
type ItemStore interface {
	ItemRepository
	// FindPlace returns where an item that exists is in the tree.
	FindPlace(ctx context.Context, tenantID, itemID string) (*model.ItemPlace, error)
	// CreateFolder adds the folder below its parent and returns it.
	CreateFolder(ctx context.Context, params model.CreateFolderParams) (*model.Item, error)
	// IsInside reports whether the item is the folder or anywhere below it.
	IsInside(ctx context.Context, tenantID, itemID, folderID string) (bool, error)
	// MoveItem changes the parent of the item, which must not be above the
	// destination, and returns it. No such item is nil with no error.
	MoveItem(ctx context.Context, params model.MoveItemParams) (*model.Item, error)
	// DeleteItem deletes the item and everything below it. They stay stored.
	DeleteItem(ctx context.Context, tenantID, itemID string) error
}
