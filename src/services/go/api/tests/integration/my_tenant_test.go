package integration

import (
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

func TestIntegrationListMyTenants(t *testing.T) {
	type listCase struct {
		caller string // "admin", "tenant" (alice) or "member" (bob)
		file   string // case file with the request and the response
	}
	tests := map[string]listCase{
		"a member of two":              {caller: "tenant", file: "list_my_tenants_alice"},
		"another member, other roles":  {caller: "member", file: "list_my_tenants_bob"},
		"the first page":               {caller: "tenant", file: "list_my_tenants_page1"},
		"the last page":                {caller: "tenant", file: "list_my_tenants_page2"},
		"a platform admin has no more": {caller: "admin", file: "list_my_tenants_none"},
	}
	api := startAdminAPI(t)
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) { runListMyTenants(t, api.conn, api.tokens[tc.caller], tc.file) })
	}
}

// Suspended and deleted tenants are left out.
func TestIntegrationListMyTenantsOnlyActive(t *testing.T) {
	api := startAdminAPI(t, "closed-tenants")
	runListMyTenants(t, api.conn, api.tokens["member"], "list_my_tenants_closed")
}

// It needs no permission, so it answers while OpenFGA cannot be reached.
func TestIntegrationListMyTenantsWithoutOpenFGA(t *testing.T) {
	api := startAdminAPI(t)
	down := api.fga
	down.APIURL = "http://127.0.0.1:1"
	runListMyTenants(t, startAPI(t, api.url, down), api.tokens["tenant"], "list_my_tenants_alice")
}

func runListMyTenants(t *testing.T, conn *grpc.ClientConn, token, file string) {
	t.Helper()
	var req apiv1.ListMyTenantsRequest
	var want apiv1.ListMyTenantsResponse
	readCase(t, file, &req, &want)

	got, err := apiv1.NewTenantServiceClient(conn).ListMyTenants(as(t, token), &req)

	if err != nil {
		t.Errorf("error = %v", err)
	}
	if diff := diffProto(&want, got); diff != "" {
		t.Errorf("response (-want +got):\n%s", diff)
	}
}

func TestIntegrationListMyTenantsRefusals(t *testing.T) {
	type refusalCase struct {
		token     func(api adminAPI) string
		pageToken string
		wantCode  codes.Code
		wantMsg   string
	}
	api := startAdminAPI(t)
	if _, err := api.db.Exec("UPDATE users SET status = 'deactivated' WHERE username = 'bob'"); err != nil {
		t.Fatal(err)
	}
	tests := map[string]refusalCase{
		"no token": {token: func(adminAPI) string { return "" }, wantCode: codes.Unauthenticated, wantMsg: "unauthenticated"},
		"a forged token": {token: func(api adminAPI) string { return api.tokens["tenant"] + "x" },
			wantCode: codes.Unauthenticated, wantMsg: "unauthenticated"},
		"deactivated after signing in": {token: func(api adminAPI) string { return api.tokens["member"] },
			wantCode: codes.Unauthenticated, wantMsg: "unauthenticated"},
		"a page token it did not make": {token: func(api adminAPI) string { return api.tokens["tenant"] }, pageToken: "x",
			wantCode: codes.InvalidArgument, wantMsg: "invalid page token"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := apiv1.NewTenantServiceClient(api.conn).ListMyTenants(as(t, tc.token(api)), &apiv1.ListMyTenantsRequest{PageToken: tc.pageToken})

			if e := status.Convert(err); e.Code() != tc.wantCode || e.Message() != tc.wantMsg {
				t.Errorf("error = %v %q, want %v %q", e.Code(), e.Message(), tc.wantCode, tc.wantMsg)
			}
			if diff := diffProto(&apiv1.ListMyTenantsResponse{}, got); diff != "" {
				t.Errorf("a refused call returned data (-want +got):\n%s", diff)
			}
		})
	}
}
