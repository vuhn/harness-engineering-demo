package admin_test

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
	adminservice "github.com/vuhn/harness-engineering-demo/api/internal/service/admin"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
	helpermocks "github.com/vuhn/harness-engineering-demo/api/internal/usecase/helper/mocks"
)

func TestGetUser(t *testing.T) {
	type viewMocks struct {
		auth  *helpermocks.MockAuthorizer
		users *gatewaymocks.MockUserRepository
	}
	type viewCase struct {
		setup   func(m viewMocks)
		want    *output.UserViewer
		wantErr error
	}
	const key = model.PermissionPlatformUserView
	boom := errors.New("boom")
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	ann := &model.User{CreatedAt: at, ID: "u9", Username: "ann", DisplayName: "Ann", Status: model.UserActive}
	annOut := output.User{CreatedAt: at, ID: "u9", Username: "ann", DisplayName: "Ann", Status: "active"}
	allow := func(m viewMocks) {
		m.auth.EXPECT().Authorize(gomock.Any(), "tok", key, model.PlatformObject).Return("u", nil)
	}

	tests := map[string]viewCase{
		"denied reads nothing": {wantErr: apperror.ErrPermissionDenied, setup: func(m viewMocks) {
			m.auth.EXPECT().Authorize(gomock.Any(), "tok", key, model.PlatformObject).Return("", apperror.ErrPermissionDenied)
		}},
		"with memberships": {want: &output.UserViewer{User: annOut, Memberships: []output.UserMembership{
			{TenantID: "t1", TenantName: "Acme", TenantStatus: "active", Role: "tenant_admin"}}},
			setup: func(m viewMocks) {
				gomock.InOrder(
					m.auth.EXPECT().Authorize(gomock.Any(), "tok", key, model.PlatformObject).Return("u", nil),
					m.users.EXPECT().FindUserProfile(gomock.Any(), "u9").Return(ann, nil),
					m.users.EXPECT().ListUserMemberships(gomock.Any(), "u9").Return([]model.UserMembership{
						{TenantID: "t1", TenantName: "Acme", TenantStatus: model.TenantActive, Role: model.RoleTenantAdmin}}, nil),
				)
			}},
		"without memberships": {want: &output.UserViewer{User: annOut}, setup: func(m viewMocks) {
			allow(m)
			m.users.EXPECT().FindUserProfile(gomock.Any(), "u9").Return(ann, nil)
			m.users.EXPECT().ListUserMemberships(gomock.Any(), "u9").Return(nil, nil)
		}},
		"unknown": {wantErr: apperror.ErrNotFound, setup: func(m viewMocks) {
			allow(m)
			m.users.EXPECT().FindUserProfile(gomock.Any(), "u9").Return(nil, nil)
		}},
		"find fails": {wantErr: apperror.ErrUnavailable, setup: func(m viewMocks) {
			allow(m)
			m.users.EXPECT().FindUserProfile(gomock.Any(), "u9").Return(nil, boom)
		}},
		"memberships fail": {wantErr: apperror.ErrUnavailable, setup: func(m viewMocks) {
			allow(m)
			m.users.EXPECT().FindUserProfile(gomock.Any(), "u9").Return(ann, nil)
			m.users.EXPECT().ListUserMemberships(gomock.Any(), "u9").Return(nil, boom)
		}},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := viewMocks{auth: helpermocks.NewMockAuthorizer(ctrl), users: gatewaymocks.NewMockUserRepository(ctrl)}
			tc.setup(m)

			out, err := adminservice.NewUserViewerService(m.auth, m.users).
				GetUser(context.Background(), input.UserViewer{Token: "tok", UserID: "u9"})

			if diff := cmp.Diff(tc.want, out); diff != "" || !errors.Is(err, tc.wantErr) {
				t.Errorf("GetUser (-want +got):\n%s\nerror = %v, want %v", diff, err, tc.wantErr)
			}
		})
	}
}
