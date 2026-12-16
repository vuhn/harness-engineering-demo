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
	"github.com/vuhn/harness-engineering-demo/api/internal/service/helper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
	helpermocks "github.com/vuhn/harness-engineering-demo/api/internal/usecase/helper/mocks"
)

func TestListTenants(t *testing.T) {
	type listMocks struct {
		auth    *helpermocks.MockAuthorizer
		tenants *gatewaymocks.MockTenantRepository
	}
	type listCase struct {
		in      input.TenantLister
		setup   func(m listMocks)
		want    *output.TenantLister
		wantErr error
	}
	const (
		id1 = "00000002-0000-4000-8000-000000000001"
		id2 = "00000002-0000-4000-8000-000000000002"
	)
	const key = model.PermissionPlatformTenantList
	created := time.Unix(1_800_000_000, 0)
	boom := errors.New("boom")
	acme := model.Tenant{ID: id1, Name: "Acme", Status: model.TenantActive, CreatedAt: created}
	globex := model.Tenant{ID: id2, Name: "Globex", Status: model.TenantSuspended, CreatedAt: created}
	outAcme := output.Tenant{ID: id1, Name: "Acme", Status: "active", TenantAdminCount: 1, MemberCount: 2, CreatedAt: created}
	outGlobex := output.Tenant{ID: id2, Name: "Globex", Status: "suspended", CreatedAt: created}

	tests := map[string]listCase{
		"denied reads nothing, not even the token of the page": {in: input.TenantLister{Token: "t", PageToken: "%"},
			wantErr: apperror.ErrPermissionDenied, setup: func(m listMocks) {
				m.auth.EXPECT().Authorize(gomock.Any(), "t", key, model.PlatformObject).Return("", apperror.ErrPermissionDenied)
			}},
		"a page token it did not make": {in: input.TenantLister{Token: "t", PageToken: "%"},
			wantErr: apperror.ErrInvalidInput, setup: func(m listMocks) {
				m.auth.EXPECT().Authorize(gomock.Any(), "t", key, model.PlatformObject).Return("u", nil)
			}},
		"one page of 50 by default, a member-less tenant counts 0": {in: input.TenantLister{Token: "t"},
			want: &output.TenantLister{Tenants: []output.Tenant{outAcme, outGlobex}}, setup: func(m listMocks) {
				gomock.InOrder(
					m.auth.EXPECT().Authorize(gomock.Any(), "t", key, model.PlatformObject).Return("u", nil),
					m.tenants.EXPECT().ListTenants(gomock.Any(), model.ListTenantsParams{Limit: 51}).Return([]model.Tenant{acme, globex}, nil),
					m.tenants.EXPECT().CountMembers(gomock.Any(), []string{id1, id2}).
						Return(map[string]model.MemberCounts{id1: {Admins: 1, Members: 2}}, nil),
				)
			}},
		"one more row gives a token, after the cursor and of one status": {
			in:   input.TenantLister{Token: "t", PageSize: 1, Status: "active", PageToken: helper.EncodePageToken("Aaa", id2)},
			want: &output.TenantLister{Tenants: []output.Tenant{outAcme}, NextPageToken: helper.EncodePageToken("Acme", id1)},
			setup: func(m listMocks) {
				m.auth.EXPECT().Authorize(gomock.Any(), "t", key, model.PlatformObject).Return("u", nil)
				m.tenants.EXPECT().ListTenants(gomock.Any(), model.ListTenantsParams{Status: model.TenantActive,
					After: model.TenantCursor{Name: "Aaa", ID: id2}, Limit: 2}).Return([]model.Tenant{acme, globex}, nil)
				m.tenants.EXPECT().CountMembers(gomock.Any(), []string{id1}).
					Return(map[string]model.MemberCounts{id1: {Admins: 1, Members: 2}}, nil)
			}},
		"no tenant, no count": {in: input.TenantLister{Token: "t"}, want: &output.TenantLister{}, setup: func(m listMocks) {
			m.auth.EXPECT().Authorize(gomock.Any(), "t", key, model.PlatformObject).Return("u", nil)
			m.tenants.EXPECT().ListTenants(gomock.Any(), model.ListTenantsParams{Limit: 51}).Return(nil, nil)
		}},
		"list fails": {in: input.TenantLister{Token: "t"}, wantErr: apperror.ErrUnavailable, setup: func(m listMocks) {
			m.auth.EXPECT().Authorize(gomock.Any(), "t", key, model.PlatformObject).Return("u", nil)
			m.tenants.EXPECT().ListTenants(gomock.Any(), model.ListTenantsParams{Limit: 51}).Return(nil, boom)
		}},
		"count fails": {in: input.TenantLister{Token: "t"}, wantErr: apperror.ErrUnavailable, setup: func(m listMocks) {
			m.auth.EXPECT().Authorize(gomock.Any(), "t", key, model.PlatformObject).Return("u", nil)
			m.tenants.EXPECT().ListTenants(gomock.Any(), model.ListTenantsParams{Limit: 51}).Return([]model.Tenant{acme}, nil)
			m.tenants.EXPECT().CountMembers(gomock.Any(), []string{id1}).Return(nil, boom)
		}},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := listMocks{auth: helpermocks.NewMockAuthorizer(ctrl), tenants: gatewaymocks.NewMockTenantRepository(ctrl)}
			tc.setup(m)

			out, err := adminservice.NewTenantListerService(m.auth, m.tenants).ListTenants(context.Background(), tc.in)

			if diff := cmp.Diff(tc.want, out); diff != "" || !errors.Is(err, tc.wantErr) {
				t.Errorf("ListTenants (-want +got):\n%s\nerror = %v, want %v", diff, err, tc.wantErr)
			}
		})
	}
}
