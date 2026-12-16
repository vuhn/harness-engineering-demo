package admin_test

import (
	"context"
	"errors"
	"testing"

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

func TestGetTenant(t *testing.T) {
	type viewMocks struct {
		auth    *helpermocks.MockAuthorizer
		tenants *gatewaymocks.MockTenantRepository
	}
	type viewCase struct {
		setup   func(m viewMocks)
		want    *output.TenantViewer
		wantErr error
	}
	const key = model.PermissionPlatformTenantView
	boom := errors.New("boom")
	acme := &model.Tenant{ID: "t1", Name: "Acme", Status: model.TenantActive}
	counts := map[string]model.MemberCounts{"t1": {Admins: 1, Members: 2}}
	allow := func(m viewMocks) {
		m.auth.EXPECT().Authorize(gomock.Any(), "tok", key, model.PlatformObject).Return("u", nil)
	}

	tests := map[string]viewCase{
		"denied reads nothing": {wantErr: apperror.ErrPermissionDenied, setup: func(m viewMocks) {
			m.auth.EXPECT().Authorize(gomock.Any(), "tok", key, model.PlatformObject).Return("", apperror.ErrPermissionDenied)
		}},
		"ok": {want: &output.TenantViewer{AssistantEnabled: true, Tenant: output.Tenant{
			ID: "t1", Name: "Acme", Status: "active", TenantAdminCount: 1, MemberCount: 2}},
			setup: func(m viewMocks) {
				gomock.InOrder(
					m.auth.EXPECT().Authorize(gomock.Any(), "tok", key, model.PlatformObject).Return("u", nil),
					m.tenants.EXPECT().FindTenant(gomock.Any(), "t1").Return(acme, nil),
					m.tenants.EXPECT().CountMembers(gomock.Any(), []string{"t1"}).Return(counts, nil),
					m.tenants.EXPECT().AssistantEnabled(gomock.Any(), "t1").Return(true, nil),
				)
			}},
		"unknown or deleted": {wantErr: apperror.ErrNotFound, setup: func(m viewMocks) {
			allow(m)
			m.tenants.EXPECT().FindTenant(gomock.Any(), "t1").Return(nil, nil)
		}},
		"find fails": {wantErr: apperror.ErrUnavailable, setup: func(m viewMocks) {
			allow(m)
			m.tenants.EXPECT().FindTenant(gomock.Any(), "t1").Return(nil, boom)
		}},
		"count fails": {wantErr: apperror.ErrUnavailable, setup: func(m viewMocks) {
			allow(m)
			m.tenants.EXPECT().FindTenant(gomock.Any(), "t1").Return(acme, nil)
			m.tenants.EXPECT().CountMembers(gomock.Any(), []string{"t1"}).Return(nil, boom)
		}},
		"switch fails": {wantErr: apperror.ErrUnavailable, setup: func(m viewMocks) {
			allow(m)
			m.tenants.EXPECT().FindTenant(gomock.Any(), "t1").Return(acme, nil)
			m.tenants.EXPECT().CountMembers(gomock.Any(), []string{"t1"}).Return(counts, nil)
			m.tenants.EXPECT().AssistantEnabled(gomock.Any(), "t1").Return(false, boom)
		}},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := viewMocks{auth: helpermocks.NewMockAuthorizer(ctrl), tenants: gatewaymocks.NewMockTenantRepository(ctrl)}
			tc.setup(m)

			out, err := adminservice.NewTenantViewerService(m.auth, m.tenants).
				GetTenant(context.Background(), input.TenantViewer{Token: "tok", TenantID: "t1"})

			if diff := cmp.Diff(tc.want, out); diff != "" || !errors.Is(err, tc.wantErr) {
				t.Errorf("GetTenant (-want +got):\n%s\nerror = %v, want %v", diff, err, tc.wantErr)
			}
		})
	}
}
