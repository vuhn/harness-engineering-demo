package helper

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
)

// ItemPager lists what a user may view, for the operations that authorized them
// to list. Each item is checked, and one they may not view is left out without a
// trace.
type ItemPager interface {
	// ListVisible returns one page: folders first, then documents, by name. A
	// malformed page token is apperror.ErrInvalidInput. It returns ErrUnavailable
	// when any item could not be checked, or when too many were read without
	// filling the page.
	ListVisible(ctx context.Context, params model.ListVisibleItemsParams) (*model.ItemPage, error)
}
