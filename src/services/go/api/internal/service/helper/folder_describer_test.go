package helper_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"go.uber.org/mock/gomock"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	gatewaymocks "github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/service/helper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
)

func TestCheckedFolderDescriber(t *testing.T) {
	type describeMocks struct {
		items  *gatewaymocks.MockItemRepository
		access *gatewaymocks.MockAccessChecker
	}
	type describeCase struct {
		setup   func(m describeMocks)
		want    *output.Folder
		wantErr error
	}
	boom := errors.New("boom")
	created, updated := time.Unix(1, 0), time.Unix(2, 0)
	folder := model.Item{ID: "f3", TenantID: "t1", Kind: model.ItemFolder, Name: "Plans", OwnerID: "u2", OwnerName: "Bob", CreatedAt: created, UpdatedAt: updated}
	ancestors := []model.Item{{ID: "f1", Kind: model.ItemFolder, Name: "Top"}, {ID: "f2", Kind: model.ItemFolder, Name: "Middle"}}
	object := func(id string) model.Object { return model.Object{Type: model.ObjectFolder, ID: id} }
	checks := []model.AccessCheck{
		{Permission: "tenant.folder.create", Object: object("f3")},
		{Permission: "tenant.folder.edit", Object: object("f3")},
		{Permission: "tenant.folder.move", Object: object("f3")},
		{Permission: "tenant.folder.delete", Object: object("f3")},
		{Permission: "tenant.folder.view", Object: object("f1")},
		{Permission: "tenant.folder.view", Object: object("f2")},
	}
	described := func(above []output.ItemAncestor, actions ...string) *output.Folder {
		return &output.Folder{ID: "f3", Name: "Plans", OwnerID: "u2", OwnerName: "Bob", CreatedAt: created, UpdatedAt: updated,
			Ancestors: above, AllowedActions: actions}
	}
	tests := map[string]describeCase{
		"everything allowed": {
			want: described([]output.ItemAncestor{{ID: "f1", Name: "Top"}, {ID: "f2", Name: "Middle"}}, "create", "edit", "move", "delete"),
			setup: func(m describeMocks) {
				gomock.InOrder(
					m.items.EXPECT().ListAncestors(gomock.Any(), "t1", "f3").Return(ancestors, nil),
					m.access.EXPECT().BatchCheck(gomock.Any(), "u1", checks).Return([]bool{true, true, true, true, true, true}, nil),
				)
			}},
		"a refused action and a hidden ancestor are left out": {
			want: described([]output.ItemAncestor{{ID: "f2", Name: "Middle"}}, "edit", "delete"), setup: func(m describeMocks) {
				m.items.EXPECT().ListAncestors(gomock.Any(), "t1", "f3").Return(ancestors, nil)
				m.access.EXPECT().BatchCheck(gomock.Any(), "u1", checks).Return([]bool{false, true, false, true, false, true}, nil)
			}},
		"the store is down": {wantErr: apperror.ErrUnavailable, setup: func(m describeMocks) {
			m.items.EXPECT().ListAncestors(gomock.Any(), "t1", "f3").Return(nil, boom)
		}},
		"the checks fail": {wantErr: apperror.ErrUnavailable, setup: func(m describeMocks) {
			m.items.EXPECT().ListAncestors(gomock.Any(), "t1", "f3").Return(ancestors, nil)
			m.access.EXPECT().BatchCheck(gomock.Any(), "u1", checks).Return([]bool{true, true, true, true, true, true}, boom)
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := describeMocks{items: gatewaymocks.NewMockItemRepository(ctrl), access: gatewaymocks.NewMockAccessChecker(ctrl)}
			tc.setup(m)

			got, err := helper.NewCheckedFolderDescriber(m.items, m.access).DescribeFolder(context.Background(), "u1", folder)

			if diff := cmp.Diff(tc.want, got); diff != "" || !errors.Is(err, tc.wantErr) {
				t.Errorf("DescribeFolder (-want +got):\n%s\nerror = %v, want %v", diff, err, tc.wantErr)
			}
		})
	}
}
