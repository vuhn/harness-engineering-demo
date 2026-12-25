package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
	"go.uber.org/mock/gomock"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	gatewaymocks "github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/service"
	"github.com/vuhn/harness-engineering-demo/api/internal/service/helper"
	helpermocks "github.com/vuhn/harness-engineering-demo/api/internal/usecase/helper/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
)

func TestListMyTenants(t *testing.T) {
	type listMocks struct {
		callers *helpermocks.MockCallerIdentifier
		tenants *gatewaymocks.MockTenantRepository
	}
	type listCase struct {
		in      input.MyTenantLister
		setup   func(m listMocks)
		want    *output.MyTenantLister
		wantErr error
	}
	const (
		id1 = "00000002-0000-4000-8000-000000000001"
		id2 = "00000002-0000-4000-8000-000000000002"
	)
	acme := model.UserMembership{TenantID: id1, TenantName: "Acme", TenantStatus: model.TenantActive, Role: model.RoleTenantAdmin}
	globex := model.UserMembership{TenantID: id2, TenantName: "Globex", TenantStatus: model.TenantActive, Role: model.RoleCustom}
	outAcme := output.MyTenant{ID: id1, Name: "Acme", Role: "tenant_admin"}
	outGlobex := output.MyTenant{ID: id2, Name: "Globex", Role: "custom"}

	tests := map[string]listCase{
		"an unknown caller reads nothing, not even the token of the page": {in: input.MyTenantLister{Token: "t", PageToken: "%"},
			wantErr: apperror.ErrUnauthenticated, setup: func(m listMocks) {
				m.callers.EXPECT().Identify(gomock.Any(), "t").Return("", apperror.ErrUnauthenticated)
			}},
		"a page token it did not make": {in: input.MyTenantLister{Token: "t", PageToken: "%"},
			wantErr: apperror.ErrInvalidInput, setup: func(m listMocks) {
				m.callers.EXPECT().Identify(gomock.Any(), "t").Return("u1", nil)
			}},
		"the caller's own, one page of 50 by default": {in: input.MyTenantLister{Token: "t"},
			want: &output.MyTenantLister{Tenants: []output.MyTenant{outAcme, outGlobex}}, setup: func(m listMocks) {
				gomock.InOrder(
					m.callers.EXPECT().Identify(gomock.Any(), "t").Return("u1", nil),
					m.tenants.EXPECT().ListActiveTenantsOfUser(gomock.Any(), model.ListUserTenantsParams{UserID: "u1", Limit: 51}).
						Return([]model.UserMembership{acme, globex}, nil),
				)
			}},
		"one more row gives a token, after the cursor": {
			in:   input.MyTenantLister{Token: "t", PageSize: 1, PageToken: helper.EncodePageToken("Aaa", id2)},
			want: &output.MyTenantLister{Tenants: []output.MyTenant{outAcme}, NextPageToken: helper.EncodePageToken("Acme", id1)},
			setup: func(m listMocks) {
				m.callers.EXPECT().Identify(gomock.Any(), "t").Return("u1", nil)
				m.tenants.EXPECT().ListActiveTenantsOfUser(gomock.Any(), model.ListUserTenantsParams{UserID: "u1",
					After: model.TenantCursor{Name: "Aaa", ID: id2}, Limit: 2}).Return([]model.UserMembership{acme, globex}, nil)
			}},
		"no tenant": {in: input.MyTenantLister{Token: "t"}, want: &output.MyTenantLister{}, setup: func(m listMocks) {
			m.callers.EXPECT().Identify(gomock.Any(), "t").Return("u1", nil)
			m.tenants.EXPECT().ListActiveTenantsOfUser(gomock.Any(), model.ListUserTenantsParams{UserID: "u1", Limit: 51}).Return(nil, nil)
		}},
		"the store is down": {in: input.MyTenantLister{Token: "t"}, wantErr: apperror.ErrUnavailable, setup: func(m listMocks) {
			m.callers.EXPECT().Identify(gomock.Any(), "t").Return("u1", nil)
			m.tenants.EXPECT().ListActiveTenantsOfUser(gomock.Any(), model.ListUserTenantsParams{UserID: "u1", Limit: 51}).
				Return(nil, errors.New("boom"))
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := listMocks{callers: helpermocks.NewMockCallerIdentifier(ctrl), tenants: gatewaymocks.NewMockTenantRepository(ctrl)}
			tc.setup(m)

			out, err := service.NewMyTenantListerService(m.callers, m.tenants).ListMyTenants(context.Background(), tc.in)

			if diff := cmp.Diff(tc.want, out); diff != "" || !errors.Is(err, tc.wantErr) {
				t.Errorf("ListMyTenants (-want +got):\n%s\nerror = %v, want %v", diff, err, tc.wantErr)
			}
		})
	}
}
