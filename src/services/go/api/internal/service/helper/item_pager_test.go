package helper_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"
	"go.uber.org/mock/gomock"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	gatewaymocks "github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/service/helper"
)

func TestVisibleItemPager(t *testing.T) {
	type pagerMocks struct {
		items  *gatewaymocks.MockItemRepository
		access *gatewaymocks.MockAccessChecker
	}
	type pagerCase struct {
		params  model.ListVisibleItemsParams
		setup   func(m pagerMocks)
		want    *model.ItemPage
		wantErr error
	}
	boom := errors.New("boom")
	folder := func(n int) model.Item {
		return model.Item{ID: fmt.Sprintf("00000004-0000-4000-8000-%012d", n), Kind: model.ItemFolder, Name: fmt.Sprintf("f%03d", n)}
	}
	folders := func(from, to int) []model.Item {
		var items []model.Item
		for n := from; n < to; n++ {
			items = append(items, folder(n))
		}
		return items
	}
	token := func(i model.Item) string {
		return helper.EncodeItemPageToken(model.ItemCursor{Kind: i.Kind, Name: i.Name, ID: i.ID})
	}
	after := func(i model.Item) model.ItemCursor { return model.ItemCursor{Kind: i.Kind, Name: i.Name, ID: i.ID} }
	read := func(cursor model.ItemCursor) model.ListItemsParams {
		return model.ListItemsParams{TenantID: "t1", FolderID: "p1", OwnerID: "u1", After: cursor, Limit: 50}
	}
	views := func(items []model.Item) []model.AccessCheck {
		var checks []model.AccessCheck
		for _, i := range items {
			checks = append(checks, model.AccessCheck{Permission: "tenant.folder.view", Object: model.Object{Type: "folder", ID: i.ID}})
		}
		return checks
	}
	// n answers, all yes but the hidden ones
	yes := func(n int, hidden ...int) []bool {
		allowed := make([]bool, n)
		for i := range allowed {
			allowed[i] = true
		}
		for _, i := range hidden {
			allowed[i] = false
		}
		return allowed
	}
	params := func(size int, pageToken string) model.ListVisibleItemsParams {
		return model.ListVisibleItemsParams{CallerID: "u1", TenantID: "t1", FolderID: "p1", PageSize: size, PageToken: pageToken}
	}
	document := model.Item{ID: "00000004-0000-4000-8000-00000000000d", Kind: model.ItemDocument, Name: "a.md"}

	tests := map[string]pagerCase{
		"each kind is checked with its own view key": {params: params(2, ""),
			want: &model.ItemPage{Items: []model.Item{folder(1), document}}, setup: func(m pagerMocks) {
				gomock.InOrder(
					m.items.EXPECT().ListItems(gomock.Any(), read(model.ItemCursor{})).Return([]model.Item{folder(1), document}, nil),
					m.access.EXPECT().BatchCheck(gomock.Any(), "u1", []model.AccessCheck{
						{Permission: "tenant.folder.view", Object: model.Object{Type: "folder", ID: folder(1).ID}},
						{Permission: "tenant.document.view", Object: model.Object{Type: "document", ID: document.ID}},
					}).Return(yes(2), nil),
				)
			}},
		"nothing there asks for no check": {params: params(2, ""), want: &model.ItemPage{}, setup: func(m pagerMocks) {
			m.items.EXPECT().ListItems(gomock.Any(), read(model.ItemCursor{})).Return(nil, nil)
		}},
		"the token names the last item shown, not the hidden ones around it": {params: params(2, ""),
			want: &model.ItemPage{Items: []model.Item{folder(1), folder(3)}, NextPageToken: token(folder(3))}, setup: func(m pagerMocks) {
				m.items.EXPECT().ListItems(gomock.Any(), read(model.ItemCursor{})).Return(folders(0, 6), nil)
				m.access.EXPECT().BatchCheck(gomock.Any(), "u1", views(folders(0, 6))).Return(yes(6, 0, 2, 4), nil)
			}},
		"only hidden items are left: no next page": {params: params(2, ""),
			want: &model.ItemPage{Items: folders(0, 2)}, setup: func(m pagerMocks) {
				m.items.EXPECT().ListItems(gomock.Any(), read(model.ItemCursor{})).Return(folders(0, 4), nil)
				m.access.EXPECT().BatchCheck(gomock.Any(), "u1", views(folders(0, 4))).Return(yes(4, 2, 3), nil)
			}},
		"goes on after the token": {params: params(2, token(folder(7))),
			want: &model.ItemPage{Items: folders(8, 9)}, setup: func(m pagerMocks) {
				m.items.EXPECT().ListItems(gomock.Any(), read(after(folder(7)))).Return(folders(8, 9), nil)
				m.access.EXPECT().BatchCheck(gomock.Any(), "u1", views(folders(8, 9))).Return(yes(1), nil)
			}},
		"50 by default, read on for the next one": {params: params(0, ""),
			want: &model.ItemPage{Items: folders(0, 50), NextPageToken: token(folder(49))}, setup: func(m pagerMocks) {
				gomock.InOrder(
					m.items.EXPECT().ListItems(gomock.Any(), read(model.ItemCursor{})).Return(folders(0, 50), nil),
					m.access.EXPECT().BatchCheck(gomock.Any(), "u1", views(folders(0, 50))).Return(yes(50), nil),
					m.items.EXPECT().ListItems(gomock.Any(), read(after(folder(49)))).Return(folders(50, 51), nil),
					m.access.EXPECT().BatchCheck(gomock.Any(), "u1", views(folders(50, 51))).Return(yes(1), nil),
				)
			}},
		"500 read and the page is not full": {params: params(2, ""), wantErr: apperror.ErrUnavailable, setup: func(m pagerMocks) {
			m.items.EXPECT().ListItems(gomock.Any(), gomock.Any()).Return(folders(0, 50), nil).Times(10)
			m.access.EXPECT().BatchCheck(gomock.Any(), "u1", views(folders(0, 50))).Return(make([]bool, 50), nil).Times(9)
			m.access.EXPECT().BatchCheck(gomock.Any(), "u1", views(folders(0, 50))).Return(yes(50, except(50, 0)...), nil)
		}},
		"500 read and the page is just full": {params: params(1, ""),
			want: &model.ItemPage{Items: folders(0, 1), NextPageToken: token(folder(0))}, setup: func(m pagerMocks) {
				m.items.EXPECT().ListItems(gomock.Any(), gomock.Any()).Return(folders(0, 50), nil).Times(10)
				m.access.EXPECT().BatchCheck(gomock.Any(), "u1", views(folders(0, 50))).Return(make([]bool, 50), nil).Times(9)
				m.access.EXPECT().BatchCheck(gomock.Any(), "u1", views(folders(0, 50))).Return(yes(50, except(50, 0)...), nil)
			}},
		"a malformed token reads nothing": {params: params(2, "x"), wantErr: apperror.ErrInvalidInput, setup: func(pagerMocks) {}},
		"the store is down": {params: params(2, ""), wantErr: apperror.ErrUnavailable, setup: func(m pagerMocks) {
			m.items.EXPECT().ListItems(gomock.Any(), gomock.Any()).Return(nil, boom)
		}},
		"a check fails: no part of the page is returned": {params: params(2, ""), wantErr: apperror.ErrUnavailable, setup: func(m pagerMocks) {
			m.items.EXPECT().ListItems(gomock.Any(), gomock.Any()).Return(folders(0, 2), nil)
			m.access.EXPECT().BatchCheck(gomock.Any(), "u1", gomock.Any()).Return(yes(2), boom)
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := pagerMocks{items: gatewaymocks.NewMockItemRepository(ctrl), access: gatewaymocks.NewMockAccessChecker(ctrl)}
			tc.setup(m)

			got, err := helper.NewVisibleItemPager(m.items, m.access).ListVisible(context.Background(), tc.params)

			if diff := cmp.Diff(tc.want, got); diff != "" || !errors.Is(err, tc.wantErr) {
				t.Errorf("ListVisible (-want +got):\n%s\nerror = %v, want %v", diff, err, tc.wantErr)
			}
		})
	}
}

// except is every index below n but the kept one.
func except(n, kept int) []int {
	var indexes []int
	for i := range n {
		if i != kept {
			indexes = append(indexes, i)
		}
	}
	return indexes
}
