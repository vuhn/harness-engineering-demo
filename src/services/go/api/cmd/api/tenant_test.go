package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"slices"
	"strconv"
	"testing"
	"time"

	"go.uber.org/mock/gomock"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	gatewaymocks "github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/jwt"
	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
)

// dial serves srv on a free port and returns a connection to it.
func dial(t *testing.T, srv *grpc.Server) *grpc.ClientConn {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)
	conn, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

// as is a context that carries the token, or nothing when it is empty.
func as(t *testing.T, token string) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)
	if token == "" {
		return ctx
	}
	return metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+token)
}

// storeMocks are the stores behind the real handlers, services, authorizer and
// token check.
type storeMocks struct {
	users   *gatewaymocks.MockUserRepository
	access  *gatewaymocks.MockAccessChecker
	tenants *gatewaymocks.MockTenantRepository
}

// serveMocks serves the composition root over new mocks of the stores.
func serveMocks(t *testing.T) (storeMocks, adminv1.TenantServiceClient) {
	t.Helper()
	ctrl := gomock.NewController(t)
	m := storeMocks{
		users:   gatewaymocks.NewMockUserRepository(ctrl),
		access:  gatewaymocks.NewMockAccessChecker(ctrl),
		tenants: gatewaymocks.NewMockTenantRepository(ctrl),
	}
	srv, err := newServer(config{tokenSecret: testSecret}, stores{users: m.users, access: m.access, tenants: m.tenants},
		slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	return m, adminv1.NewTenantServiceClient(dial(t, srv))
}

// issue returns a token of the user u1.
func issue(t *testing.T) string {
	t.Helper()
	issued, err := jwt.NewTokenIssuer([]byte(testSecret), tokenIssuer, time.Hour, time.Now).IssueToken(context.Background(), "u1")
	if err != nil {
		t.Fatal(err)
	}
	return issued.Value
}

var (
	activeUser = &model.User{ID: "u1", Status: model.UserActive}
)

func TestListTenantsEndToEnd(t *testing.T) {
	type listCase struct {
		token      string
		status     string
		setup      func(m storeMocks)
		wantCode   codes.Code
		wantTenant []string
	}
	const key = model.PermissionPlatformTenantList
	token := issue(t)
	check := func(m storeMocks, allowed bool, err error) {
		m.users.EXPECT().FindUserByID(gomock.Any(), "u1").Return(activeUser, nil)
		m.access.EXPECT().Check(gomock.Any(), "u1", key, model.PlatformObject).Return(allowed, err)
	}
	none := func(storeMocks) {}
	tests := map[string]listCase{
		"a platform admin": {token: token, wantCode: codes.OK, wantTenant: []string{"Acme 1/2"}, setup: func(m storeMocks) {
			check(m, true, nil)
			m.tenants.EXPECT().ListTenants(gomock.Any(), model.ListTenantsParams{Limit: 51}).
				Return([]model.Tenant{{ID: "t1", Name: "Acme", Status: model.TenantActive}}, nil)
			m.tenants.EXPECT().CountMembers(gomock.Any(), []string{"t1"}).
				Return(map[string]model.MemberCounts{"t1": {Admins: 1, Members: 2}}, nil)
		}},
		"no token":       {wantCode: codes.Unauthenticated, setup: none},
		"a forged token": {token: token + "x", wantCode: codes.Unauthenticated, setup: none},
		"a deactivated user": {token: token, wantCode: codes.Unauthenticated, setup: func(m storeMocks) {
			m.users.EXPECT().FindUserByID(gomock.Any(), "u1").Return(&model.User{ID: "u1", Status: model.UserDeactivated}, nil)
		}},
		"not a platform admin": {token: token, wantCode: codes.PermissionDenied, setup: func(m storeMocks) { check(m, false, nil) }},
		"the check fails":      {token: token, wantCode: codes.Unavailable, setup: func(m storeMocks) { check(m, true, errors.New("down")) }},
		"bad input, no token":  {status: "deleted", wantCode: codes.InvalidArgument, setup: none},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			m, client := serveMocks(t)
			tc.setup(m)

			res, err := client.ListTenants(as(t, tc.token), &adminv1.ListTenantsRequest{Status: tc.status})

			if got := status.Code(err); got != tc.wantCode {
				t.Errorf("code = %v, want %v (%v)", got, tc.wantCode, err)
			}
			if got := summaries(res.GetTenants()); !slices.Equal(got, tc.wantTenant) {
				t.Errorf("tenants = %q, want %q", got, tc.wantTenant)
			}
		})
	}
}

// The RPCs of the admin services that are not built answer nothing.
func TestUnbuiltAdminRPCs(t *testing.T) {
	type unbuiltCase struct {
		method string
	}
	tests := map[string]unbuiltCase{
		"of a served service":        {method: adminv1.TenantService_ListTenantMembers_FullMethodName},
		"of another served service":  {method: adminv1.UserService_DeactivateUser_FullMethodName},
		"of a service not yet there": {method: adminv1.PlatformAdminService_GrantPlatformAdmin_FullMethodName},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			srv, err := newServer(config{tokenSecret: testSecret}, stores{}, slog.New(slog.DiscardHandler))
			if err != nil {
				t.Fatal(err)
			}

			err = dial(t, srv).Invoke(as(t, ""), tc.method, &emptypb.Empty{}, &emptypb.Empty{})

			if status.Code(err) != codes.Unimplemented {
				t.Errorf("code = %v, want Unimplemented (%v)", status.Code(err), err)
			}
		})
	}
}

// summaries is one "name admins/members" line per tenant.
func summaries(tenants []*adminv1.Tenant) []string {
	var lines []string
	for _, t := range tenants {
		lines = append(lines, t.GetName()+" "+strconv.Itoa(int(t.GetTenantAdminCount()))+"/"+strconv.Itoa(int(t.GetMemberCount())))
	}
	return lines
}

func TestGetTenantEndToEnd(t *testing.T) {
	type viewCase struct {
		token    string
		id       string
		setup    func(m storeMocks)
		wantCode codes.Code
		wantName string
	}
	const (
		key = model.PermissionPlatformTenantView
		id  = "00000002-0000-4000-8000-000000000001"
	)
	token := issue(t)
	check := func(m storeMocks, allowed bool, err error) {
		m.users.EXPECT().FindUserByID(gomock.Any(), "u1").Return(activeUser, nil)
		m.access.EXPECT().Check(gomock.Any(), "u1", key, model.PlatformObject).Return(allowed, err)
	}
	none := func(storeMocks) {}
	tests := map[string]viewCase{
		"a platform admin": {token: token, id: id, wantCode: codes.OK, wantName: "Acme", setup: func(m storeMocks) {
			check(m, true, nil)
			m.tenants.EXPECT().FindTenant(gomock.Any(), id).Return(&model.Tenant{ID: id, Name: "Acme", Status: model.TenantActive}, nil)
			m.tenants.EXPECT().CountMembers(gomock.Any(), []string{id}).Return(nil, nil)
			m.tenants.EXPECT().AssistantEnabled(gomock.Any(), id).Return(false, nil)
		}},
		"unknown": {token: token, id: id, wantCode: codes.NotFound, setup: func(m storeMocks) {
			check(m, true, nil)
			m.tenants.EXPECT().FindTenant(gomock.Any(), id).Return(nil, nil)
		}},
		"not an id":      {token: token, id: "acme", wantCode: codes.InvalidArgument, setup: none},
		"no token":       {id: id, wantCode: codes.Unauthenticated, setup: none},
		"a forged token": {token: token + "x", id: id, wantCode: codes.Unauthenticated, setup: none},
		"a deactivated user": {token: token, id: id, wantCode: codes.Unauthenticated, setup: func(m storeMocks) {
			m.users.EXPECT().FindUserByID(gomock.Any(), "u1").Return(&model.User{ID: "u1", Status: model.UserDeactivated}, nil)
		}},
		// refused before the tenant is looked up, so it is the same answer for any ID
		"refused":         {token: token, id: id, wantCode: codes.PermissionDenied, setup: func(m storeMocks) { check(m, false, nil) }},
		"the check fails": {token: token, id: id, wantCode: codes.Unavailable, setup: func(m storeMocks) { check(m, false, errors.New("down")) }},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			m, client := serveMocks(t)
			tc.setup(m)

			res, err := client.GetTenant(as(t, tc.token), &adminv1.GetTenantRequest{TenantId: tc.id})

			if status.Code(err) != tc.wantCode || res.GetTenant().GetName() != tc.wantName {
				t.Errorf("GetTenant = %q, %v, want %q, %v", res.GetTenant().GetName(), err, tc.wantName, tc.wantCode)
			}
		})
	}
}
