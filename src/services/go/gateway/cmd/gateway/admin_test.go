package main

import (
	"context"
	"net"
	"net/http"
	"sync"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
)

// adminStub stands in for the admin services of api. It answers one RPC of each
// with err and records what reached it; every other RPC is not built.
type adminStub struct {
	err   error
	block bool // wait until the call is given up
	leak  bool // send response header and trailer metadata

	mu   sync.Mutex
	call string
	md   metadata.MD
}

func (s *adminStub) record(ctx context.Context) error {
	s.mu.Lock()
	s.call, _ = grpc.Method(ctx)
	s.md, _ = metadata.FromIncomingContext(ctx)
	s.mu.Unlock()
	if s.leak {
		if err := grpc.SetHeader(ctx, metadata.Pairs("x-internal", "10.0.0.9:5432")); err != nil {
			return err
		}
		if err := grpc.SetTrailer(ctx, metadata.Pairs("x-debug", "trace")); err != nil {
			return err
		}
	}
	if s.block {
		<-ctx.Done()
		return status.FromContextError(ctx.Err()).Err()
	}
	return s.err
}

func (s *adminStub) seen() (call string, md metadata.MD) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.call, s.md
}

type tenantStub struct {
	adminv1.UnimplementedTenantServiceServer
	*adminStub
}

func (s tenantStub) ListTenants(ctx context.Context, _ *adminv1.ListTenantsRequest) (*adminv1.ListTenantsResponse, error) {
	return &adminv1.ListTenantsResponse{}, s.record(ctx)
}

func (s tenantStub) GetTenant(ctx context.Context, _ *adminv1.GetTenantRequest) (*adminv1.GetTenantResponse, error) {
	return &adminv1.GetTenantResponse{}, s.record(ctx)
}

type userStub struct {
	adminv1.UnimplementedUserServiceServer
	*adminStub
}

func (s userStub) CreateUser(ctx context.Context, _ *adminv1.CreateUserRequest) (*adminv1.CreateUserResponse, error) {
	return &adminv1.CreateUserResponse{}, s.record(ctx)
}

type membershipStub struct {
	adminv1.UnimplementedMembershipServiceServer
	*adminStub
}

func (s membershipStub) RemoveMember(ctx context.Context, _ *adminv1.RemoveMemberRequest) (*adminv1.RemoveMemberResponse, error) {
	return &adminv1.RemoveMemberResponse{}, s.record(ctx)
}

type platformAdminStub struct {
	adminv1.UnimplementedPlatformAdminServiceServer
	*adminStub
}

func (s platformAdminStub) RevokePlatformAdmin(ctx context.Context, _ *adminv1.RevokePlatformAdminRequest) (*adminv1.RevokePlatformAdminResponse, error) {
	return &adminv1.RevokePlatformAdminResponse{}, s.record(ctx)
}

// startAdminAPI serves the admin stubs on a free port and returns its address.
func startAdminAPI(t *testing.T, stub *adminStub) string {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := grpc.NewServer()
	adminv1.RegisterTenantServiceServer(srv, tenantStub{adminStub: stub})
	adminv1.RegisterUserServiceServer(srv, userStub{adminStub: stub})
	adminv1.RegisterMembershipServiceServer(srv, membershipStub{adminStub: stub})
	adminv1.RegisterPlatformAdminServiceServer(srv, platformAdminStub{adminStub: stub})
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)
	return lis.Addr().String()
}

func TestAdminRoutesEndToEnd(t *testing.T) {
	type routeCase struct {
		err        error
		method     string
		path       string
		body       string
		wantStatus int
		wantMsg    string
		wantCall   string // the RPC that reached api
	}
	const (
		service = "/vuhn.demo.api.admin.v1."
		tenants = "/v1/platform/tenants"
		list    = service + "TenantService/ListTenants"
	)
	tests := map[string]routeCase{
		"tenants": {method: http.MethodGet, path: tenants, wantStatus: http.StatusOK, wantCall: list},
		"users": {method: http.MethodPost, path: "/v1/platform/users", body: `{"username":"bo"}`,
			wantStatus: http.StatusOK, wantCall: service + "UserService/CreateUser"},
		"memberships": {method: http.MethodDelete, path: tenants + "/t1/members/u1",
			wantStatus: http.StatusOK, wantCall: service + "MembershipService/RemoveMember"},
		"platform admins": {method: http.MethodDelete, path: "/v1/platform/admins/u1",
			wantStatus: http.StatusOK, wantCall: service + "PlatformAdminService/RevokePlatformAdmin"},
		"no token": {err: status.Error(codes.Unauthenticated, "unauthenticated"), method: http.MethodGet, path: tenants,
			wantStatus: http.StatusUnauthorized, wantMsg: "unauthenticated", wantCall: list},
		"not allowed": {err: status.Error(codes.PermissionDenied, "permission denied"), method: http.MethodGet, path: tenants,
			wantStatus: http.StatusForbidden, wantMsg: "permission denied", wantCall: list},
		"unknown tenant": {err: status.Error(codes.NotFound, "not found"), method: http.MethodGet, path: tenants,
			wantStatus: http.StatusNotFound, wantMsg: "not found", wantCall: list},
		"a rule refuses": {err: status.Error(codes.Aborted, "last platform admin"), method: http.MethodDelete, path: "/v1/platform/admins/u1",
			wantStatus: http.StatusConflict, wantMsg: "last platform admin", wantCall: service + "PlatformAdminService/RevokePlatformAdmin"},
		"already there": {err: status.Error(codes.AlreadyExists, "username taken"), method: http.MethodPost, path: "/v1/platform/users", body: `{}`,
			wantStatus: http.StatusConflict, wantMsg: "username taken", wantCall: service + "UserService/CreateUser"},
		"store down is generic": {err: status.Error(codes.Unavailable, "10.0.0.1 refused"), method: http.MethodGet, path: tenants,
			wantStatus: http.StatusServiceUnavailable, wantMsg: "Service Unavailable", wantCall: list},
		"not built yet": {method: http.MethodGet, path: "/v1/platform/users",
			wantStatus: http.StatusNotImplemented, wantMsg: "Not Implemented"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			stub := &adminStub{err: tc.err}
			url := startGateway(t, config{apiTarget: startAdminAPI(t, stub), timeout: 5 * time.Second})

			code, msg := do(t, tc.method, url+tc.path,
				map[string]string{"Authorization": "Bearer token-1", "Content-Type": "application/json"}, tc.body)

			if code != tc.wantStatus || (code != http.StatusOK && msg != tc.wantMsg) {
				t.Errorf("got %d %q, want %d %q", code, msg, tc.wantStatus, tc.wantMsg)
			}
			call, md := stub.seen()
			if call != tc.wantCall {
				t.Errorf("call at api = %q, want %q", call, tc.wantCall)
			}
			if got := md.Get("authorization"); tc.wantCall != "" && (len(got) != 1 || got[0] != "Bearer token-1") {
				t.Errorf("authorization = %q, want the client's header", got)
			}
		})
	}
}
