package helper

import (
	"context"
	"fmt"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	usecasehelper "github.com/vuhn/harness-engineering-demo/api/internal/usecase/helper"
)

const (
	defaultItemPageSize = 50
	// how many items are read and checked at once
	candidateBatch = 50
	// how many are read for one page, so that nobody scans a whole tenant
	maxCandidates = 500
)

// VisibleItemPager implements usecase/helper.ItemPager: the store narrows to the
// caller's own items, then the access system decides on each.
type VisibleItemPager struct {
	items  gateway.ItemRepository
	access gateway.AccessChecker
}

var _ usecasehelper.ItemPager = (*VisibleItemPager)(nil)

// NewVisibleItemPager builds the pager.
func NewVisibleItemPager(items gateway.ItemRepository, access gateway.AccessChecker) *VisibleItemPager {
	return &VisibleItemPager{items: items, access: access}
}

// ListVisible implements usecase/helper.ItemPager. It reads on until it has one
// item more than the page, which says whether there is a next one. The token is
// of the last item shown, so it never names a hidden one.
func (p *VisibleItemPager) ListVisible(ctx context.Context, params model.ListVisibleItemsParams) (*model.ItemPage, error) {
	after, err := DecodeItemPageToken(params.PageToken)
	if err != nil {
		return nil, err
	}
	size := params.PageSize
	if size == 0 {
		size = defaultItemPageSize
	}
	var shown []model.Item
	for scanned := 0; scanned < maxCandidates; scanned += candidateBatch {
		candidates, err := p.items.ListItems(ctx, model.ListItemsParams{
			TenantID: params.TenantID, FolderID: params.FolderID, OwnerID: params.CallerID, After: after, Limit: candidateBatch,
		})
		if err != nil {
			return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("list visible items: %w", err))
		}
		visible, err := p.visible(ctx, params.CallerID, candidates)
		if err != nil {
			return nil, err
		}
		shown = append(shown, visible...)
		if len(shown) > size {
			return p.pageOf(shown[:size]), nil
		}
		if len(candidates) < candidateBatch {
			return &model.ItemPage{Items: shown}, nil
		}
		after = p.cursorOf(candidates[len(candidates)-1])
	}
	if len(shown) < size {
		return nil, apperror.ErrUnavailable.WithCause(
			fmt.Errorf("list visible items: %d read, only %d visible", maxCandidates, len(shown)))
	}
	return p.pageOf(shown), nil
}

// visible keeps the items the caller may view.
func (p *VisibleItemPager) visible(ctx context.Context, callerID string, items []model.Item) ([]model.Item, error) {
	if len(items) == 0 {
		return nil, nil
	}
	checks := make([]model.AccessCheck, len(items))
	for n, i := range items {
		checks[n] = model.AccessCheck{Permission: ItemViewPermission(i.Kind), Object: ItemObject(i.Kind, i.ID)}
	}
	allowed, err := p.access.BatchCheck(ctx, callerID, checks)
	if err != nil {
		return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("list visible items: check view: %w", err))
	}
	var visible []model.Item
	for n, i := range items {
		if allowed[n] {
			visible = append(visible, i)
		}
	}
	return visible, nil
}

// pageOf is a page with a next one.
func (p *VisibleItemPager) pageOf(items []model.Item) *model.ItemPage {
	return &model.ItemPage{Items: items, NextPageToken: EncodeItemPageToken(p.cursorOf(items[len(items)-1]))}
}

func (p *VisibleItemPager) cursorOf(i model.Item) model.ItemCursor {
	return model.ItemCursor{Kind: i.Kind, Name: i.Name, ID: i.ID}
}
