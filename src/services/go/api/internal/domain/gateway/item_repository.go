package gateway

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
)

// ItemRepository reads the stored folders and documents. It never returns a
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
}
