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
}
