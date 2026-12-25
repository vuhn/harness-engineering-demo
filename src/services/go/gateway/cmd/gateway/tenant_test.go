package main

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

// apiCall is a call as api saw it.
type apiCall struct {
	method        string
	authorization []string
}

// ownTenantsStub stands in for api's TenantService, the only service inside
// tenants that is built.
type ownTenantsStub struct {
	apiv1.UnimplementedTenantServiceServer
	err   error
	calls chan apiCall
}

func (s ownTenantsStub) ListMyTenants(ctx context.Context, _ *apiv1.ListMyTenantsRequest) (*apiv1.ListMyTenantsResponse, error) {
	s.calls <- callOf(ctx)
	return &apiv1.ListMyTenantsResponse{}, s.err
}

func callOf(ctx context.Context) apiCall {
	method, _ := grpc.Method(ctx)
	return apiCall{method: method, authorization: metadata.ValueFromIncomingContext(ctx, "authorization")}
}

// startTenantAPI serves the stub on a free port. As in api, a service that is
// not built is unknown to the server; here the call is recorded too.
func startTenantAPI(t *testing.T, err error) (string, <-chan apiCall) {
	t.Helper()
	calls := make(chan apiCall, 1)
	lis, listenErr := net.Listen("tcp", "127.0.0.1:0")
	if listenErr != nil {
		t.Fatal(listenErr)
	}
	srv := grpc.NewServer(grpc.UnknownServiceHandler(func(_ any, stream grpc.ServerStream) error {
		calls <- callOf(stream.Context())
		return status.Error(codes.Unimplemented, "unknown service")
	}))
	apiv1.RegisterTenantServiceServer(srv, ownTenantsStub{err: err, calls: calls})
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)
	return lis.Addr().String(), calls
}

func TestTenantRoutesEndToEnd(t *testing.T) {
	type routeCase struct {
		err        error // of ListMyTenants
		method     string
		path       string
		body       string
		wantStatus int
		wantMsg    string
		wantCall   string // the RPC that reached api
	}
	const (
		service = "/vuhn.demo.api.v1."
		own     = "/v1/tenants"
		inside  = own + "/t1"
		list    = service + "TenantService/ListMyTenants"
		notYet  = "Not Implemented"
	)
	tests := map[string]routeCase{
		"own tenants": {method: http.MethodGet, path: own, wantStatus: http.StatusOK, wantCall: list},
		"own tenants, no valid token": {err: status.Error(codes.Unauthenticated, "unauthenticated"), method: http.MethodGet, path: own,
			wantStatus: http.StatusUnauthorized, wantMsg: "unauthenticated", wantCall: list},
		"own tenants, store down": {err: status.Error(codes.Unavailable, "10.0.0.1 refused"), method: http.MethodGet, path: own,
			wantStatus: http.StatusServiceUnavailable, wantMsg: "Service Unavailable", wantCall: list},
		"members": {method: http.MethodPatch, path: inside + "/members/u1", body: `{"role":"member"}`,
			wantStatus: http.StatusNotImplemented, wantMsg: notYet, wantCall: service + "MemberService/ChangeMemberRole"},
		"roles": {method: http.MethodGet, path: inside + "/roles",
			wantStatus: http.StatusNotImplemented, wantMsg: notYet, wantCall: service + "RoleService/ListRoles"},
		"folders": {method: http.MethodPost, path: inside + "/folders/f1:move", body: `{}`,
			wantStatus: http.StatusNotImplemented, wantMsg: notYet, wantCall: service + "FolderService/MoveFolder"},
		"uploads": {method: http.MethodPost, path: inside + "/uploads/p1:complete", body: `{}`,
			wantStatus: http.StatusNotImplemented, wantMsg: notYet, wantCall: service + "UploadService/CompleteUpload"},
		"documents": {method: http.MethodPut, path: inside + "/documents/d1/tags", body: `{"names":["a"]}`,
			wantStatus: http.StatusNotImplemented, wantMsg: notYet, wantCall: service + "DocumentService/SetDocumentTags"},
		"tags": {method: http.MethodGet, path: inside + "/tags?prefix=a",
			wantStatus: http.StatusNotImplemented, wantMsg: notYet, wantCall: service + "DocumentService/SuggestTags"},
		"comments": {method: http.MethodDelete, path: inside + "/documents/d1/comments/c1",
			wantStatus: http.StatusNotImplemented, wantMsg: notYet, wantCall: service + "CommentService/DeleteComment"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			target, calls := startTenantAPI(t, tc.err)
			url := startGateway(t, config{apiTarget: target, timeout: 5 * time.Second})

			code, msg := do(t, tc.method, url+tc.path,
				map[string]string{"Authorization": "Bearer token-1", "Content-Type": "application/json"}, tc.body)

			if code != tc.wantStatus || (code != http.StatusOK && msg != tc.wantMsg) {
				t.Errorf("got %d %q, want %d %q", code, msg, tc.wantStatus, tc.wantMsg)
			}
			select {
			case call := <-calls:
				if call.method != tc.wantCall || len(call.authorization) != 1 || call.authorization[0] != "Bearer token-1" {
					t.Errorf("api saw %+v, want %s with the client's token", call, tc.wantCall)
				}
			default:
				t.Error("no call reached api")
			}
		})
	}
}
