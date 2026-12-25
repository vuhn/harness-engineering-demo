package main

import (
	"context"
	"log/slog"
	"testing"

	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	gatewaymocks "github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

// The reads of folders over the composition root: one allowed caller, one that
// is refused with the 404 of an unknown folder.
func TestFolderReadsEndToEnd(t *testing.T) {
	type readCase struct {
		allowed  bool
		read     func(ctx context.Context, c apiv1.FolderServiceClient) (string, error)
		want     string
		wantCode codes.Code
	}
	const (
		tenantID = "00000002-0000-4000-8000-000000000001"
		folderID = "00000004-0000-4000-8000-000000000001"
	)
	top := func(ctx context.Context, c apiv1.FolderServiceClient) (string, error) {
		res, err := c.ListTopFolders(ctx, &apiv1.ListTopFoldersRequest{TenantId: tenantID})
		if len(res.GetItems()) != 1 {
			return "", err
		}
		return res.GetItems()[0].GetName(), err
	}
	get := func(ctx context.Context, c apiv1.FolderServiceClient) (string, error) {
		res, err := c.GetFolder(ctx, &apiv1.GetFolderRequest{TenantId: tenantID, FolderId: folderID})
		return res.GetFolder().GetName(), err
	}
	children := func(ctx context.Context, c apiv1.FolderServiceClient) (string, error) {
		res, err := c.ListFolderChildren(ctx, &apiv1.ListFolderChildrenRequest{TenantId: tenantID, FolderId: folderID})
		if len(res.GetItems()) != 1 {
			return "", err
		}
		return res.GetItems()[0].GetName(), err
	}
	tests := map[string]readCase{
		"top level":         {allowed: true, read: top, want: "Plans"},
		"top level refused": {read: top, wantCode: codes.NotFound},
		"folder":            {allowed: true, read: get, want: "Plans"},
		"folder refused":    {read: get, wantCode: codes.NotFound},
		"content":           {allowed: true, read: children, want: "Plans"},
		"content refused":   {read: children, wantCode: codes.NotFound},
	}
	folder := model.Item{ID: folderID, TenantID: tenantID, Kind: model.ItemFolder, Name: "Plans", OwnerID: "u1"}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			users := gatewaymocks.NewMockUserRepository(ctrl)
			tenants := gatewaymocks.NewMockTenantRepository(ctrl)
			items := gatewaymocks.NewMockItemRepository(ctrl)
			access := gatewaymocks.NewMockAccessChecker(ctrl)
			// which calls are made is the subject of the service tests
			users.EXPECT().FindUserByID(gomock.Any(), "u1").Return(activeUser, nil).AnyTimes()
			tenants.EXPECT().FindTenant(gomock.Any(), tenantID).Return(&model.Tenant{ID: tenantID, Status: model.TenantActive}, nil).AnyTimes()
			items.EXPECT().FindItem(gomock.Any(), gomock.Any()).Return(&folder, nil).AnyTimes()
			items.EXPECT().ListItems(gomock.Any(), gomock.Any()).Return([]model.Item{folder}, nil).AnyTimes()
			items.EXPECT().ListAncestors(gomock.Any(), tenantID, folderID).Return(nil, nil).AnyTimes()
			access.EXPECT().Check(gomock.Any(), "u1", gomock.Any(), gomock.Any()).Return(tc.allowed, nil).AnyTimes()
			access.EXPECT().BatchCheck(gomock.Any(), "u1", gomock.Any()).DoAndReturn(
				func(_ context.Context, _ string, checks []model.AccessCheck) ([]bool, error) {
					allowed := make([]bool, len(checks))
					for i := range allowed {
						allowed[i] = tc.allowed
					}
					return allowed, nil
				}).AnyTimes()
			srv, err := newServer(config{tokenSecret: testSecret},
				stores{users: users, tenants: tenants, items: items, access: access}, slog.New(slog.DiscardHandler))
			if err != nil {
				t.Fatal(err)
			}

			got, err := tc.read(as(t, issue(t)), apiv1.NewFolderServiceClient(dial(t, srv)))

			if got != tc.want || status.Code(err) != tc.wantCode {
				t.Errorf("read = %q, %v, want %q, %v", got, err, tc.want, tc.wantCode)
			}
		})
	}
}
