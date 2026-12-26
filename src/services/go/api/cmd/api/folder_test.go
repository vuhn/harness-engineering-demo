package main

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	gatewaymocks "github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

// Each change of a folder writes one activity entry, and the log never holds the
// name of a folder.
func TestFolderChangesAreLogged(t *testing.T) {
	type logCase struct {
		call       func(ctx context.Context, c apiv1.FolderServiceClient) error
		wantAction string
	}
	const (
		tenantID = "00000002-0000-4000-8000-000000000001"
		folderID = "00000004-0000-4000-8000-000000000001"
		parentID = "00000004-0000-4000-8000-000000000002"
		name     = "Secret plans"
	)
	tests := map[string]logCase{
		"create": {wantAction: "folder.create", call: func(ctx context.Context, c apiv1.FolderServiceClient) error {
			_, err := c.CreateFolder(ctx, &apiv1.CreateFolderRequest{TenantId: tenantID, Name: name})
			return err
		}},
		"rename": {wantAction: "folder.edit", call: func(ctx context.Context, c apiv1.FolderServiceClient) error {
			_, err := c.RenameFolder(ctx, &apiv1.RenameFolderRequest{TenantId: tenantID, FolderId: folderID, Name: name})
			return err
		}},
		"move": {wantAction: "folder.move", call: func(ctx context.Context, c apiv1.FolderServiceClient) error {
			_, err := c.MoveFolder(ctx, &apiv1.MoveFolderRequest{TenantId: tenantID, FolderId: folderID})
			return err
		}},
		"delete": {wantAction: "folder.delete", call: func(ctx context.Context, c apiv1.FolderServiceClient) error {
			_, err := c.DeleteFolder(ctx, &apiv1.DeleteFolderRequest{TenantId: tenantID, FolderId: folderID})
			return err
		}},
	}
	folder := &model.Item{ID: folderID, TenantID: tenantID, Kind: model.ItemFolder, Name: name, OwnerID: "u1"}
	for testName, tc := range tests {
		t.Run(testName, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			users := gatewaymocks.NewMockUserRepository(ctrl)
			tenants := gatewaymocks.NewMockTenantRepository(ctrl)
			items := gatewaymocks.NewMockItemStore(ctrl)
			access := gatewaymocks.NewMockAccessChecker(ctrl)
			work := gatewaymocks.NewMockUnitOfWork(ctrl)
			writer := gatewaymocks.NewMockAccessWriter(ctrl)
			// everything is allowed and every store works; what is called is the
			// subject of the service tests
			users.EXPECT().FindUserByID(gomock.Any(), "u1").Return(activeUser, nil).AnyTimes()
			tenants.EXPECT().FindTenant(gomock.Any(), tenantID).Return(&model.Tenant{ID: tenantID, Status: model.TenantActive}, nil).AnyTimes()
			access.EXPECT().Check(gomock.Any(), "u1", gomock.Any(), gomock.Any()).Return(true, nil).AnyTimes()
			access.EXPECT().BatchCheck(gomock.Any(), "u1", gomock.Any()).DoAndReturn(
				func(_ context.Context, _ string, checks []model.AccessCheck) ([]bool, error) {
					return make([]bool, len(checks)), nil
				}).AnyTimes()
			items.EXPECT().FindItem(gomock.Any(), gomock.Any()).Return(folder, nil).AnyTimes()
			items.EXPECT().ListAncestors(gomock.Any(), tenantID, folderID).Return(nil, nil).AnyTimes()
			items.EXPECT().FindPlace(gomock.Any(), tenantID, folderID).Return(&model.ItemPlace{ParentID: parentID, Level: 2}, nil).AnyTimes()
			items.EXPECT().CreateFolder(gomock.Any(), gomock.Any()).Return(folder, nil).AnyTimes()
			items.EXPECT().RenameItem(gomock.Any(), gomock.Any(), name).Return(folder, nil).AnyTimes()
			items.EXPECT().MoveItem(gomock.Any(), gomock.Any()).Return(folder, nil).AnyTimes()
			items.EXPECT().DeleteItem(gomock.Any(), tenantID, folderID).Return(nil).AnyTimes()
			writer.EXPECT().Apply(gomock.Any(), gomock.Any()).Return(nil).AnyTimes()
			work.EXPECT().Do(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
				func(ctx context.Context, _ model.Locks, fn func(context.Context, gateway.Repositories) error) error {
					return fn(ctx, gateway.Repositories{Items: items})
				}).AnyTimes()
			var logs bytes.Buffer
			srv, err := newServer(config{tokenSecret: testSecret},
				stores{users: users, tenants: tenants, items: items, access: access, work: work, writer: writer},
				slog.New(slog.NewJSONHandler(&logs, nil)))
			if err != nil {
				t.Fatal(err)
			}

			err = tc.call(as(t, issue(t)), apiv1.NewFolderServiceClient(dial(t, srv)))

			srv.GracefulStop() // every record is written
			got := logs.String()
			if err != nil || strings.Contains(got, name) || strings.Count(got, `"msg":"activity"`) != 1 ||
				!strings.Contains(got, `"actor_id":"u1","action":"`+tc.wantAction+`","target_id":"`+folderID+`"`) ||
				!strings.Contains(got, `"tenant_id":"`+tenantID+`"`) {
				t.Errorf("error = %v, logs = %s", err, got)
			}
		})
	}
}
