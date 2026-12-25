package main

import (
	"log/slog"
	"testing"

	"github.com/google/go-cmp/cmp"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/testing/protocmp"

	gatewaymocks "github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

// The access checker has no expectation: listing one's own tenants never asks it.
func TestListMyTenantsEndToEnd(t *testing.T) {
	type listCase struct {
		token    string
		pageSize int32
		setup    func(m storeMocks)
		want     *apiv1.ListMyTenantsResponse
		wantCode codes.Code
	}
	token := issue(t)
	none := func(storeMocks) {}
	tests := map[string]listCase{
		"an active user": {token: token, wantCode: codes.OK,
			want: &apiv1.ListMyTenantsResponse{Tenants: []*apiv1.MyTenant{{Id: "t1", Name: "Acme", Role: "member"}}},
			setup: func(m storeMocks) {
				m.users.EXPECT().FindUserByID(gomock.Any(), "u1").Return(activeUser, nil)
				m.tenants.EXPECT().ListActiveTenantsOfUser(gomock.Any(), model.ListUserTenantsParams{UserID: "u1", Limit: 51}).
					Return([]model.UserMembership{{TenantID: "t1", TenantName: "Acme", Role: model.RoleMember}}, nil)
			}},
		"no token":       {wantCode: codes.Unauthenticated, setup: none},
		"a forged token": {token: token + "x", wantCode: codes.Unauthenticated, setup: none},
		"a deactivated user": {token: token, wantCode: codes.Unauthenticated, setup: func(m storeMocks) {
			m.users.EXPECT().FindUserByID(gomock.Any(), "u1").Return(&model.User{ID: "u1", Status: model.UserDeactivated}, nil)
		}},
		"bad input, no token": {pageSize: 101, wantCode: codes.InvalidArgument, setup: none},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := storeMocks{
				users:   gatewaymocks.NewMockUserRepository(ctrl),
				access:  gatewaymocks.NewMockAccessChecker(ctrl),
				tenants: gatewaymocks.NewMockTenantRepository(ctrl),
			}
			tc.setup(m)
			srv, err := newServer(config{tokenSecret: testSecret}, stores{users: m.users, access: m.access, tenants: m.tenants},
				slog.New(slog.DiscardHandler))
			if err != nil {
				t.Fatal(err)
			}

			got, err := apiv1.NewTenantServiceClient(dial(t, srv)).ListMyTenants(as(t, tc.token), &apiv1.ListMyTenantsRequest{PageSize: tc.pageSize})

			if diff := cmp.Diff(tc.want, got, protocmp.Transform()); diff != "" || status.Code(err) != tc.wantCode {
				t.Errorf("ListMyTenants (-want +got):\n%s\nerror = %v, want %v", diff, err, tc.wantCode)
			}
		})
	}
}
