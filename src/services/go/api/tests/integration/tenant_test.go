package integration

import (
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
)

func TestIntegrationListTenants(t *testing.T) {
	type listTenantsCase struct {
		caller   string // "admin", "tenant" or "member"
		file     string // case file with the request and the response
		wantCode codes.Code
		wantMsg  string // the message of the error, empty when the call succeeds
	}
	tests := map[string]listTenantsCase{
		"every tenant":             {caller: "admin", file: "list_tenants_all", wantCode: codes.OK},
		"the first page":           {caller: "admin", file: "list_tenants_page1", wantCode: codes.OK},
		"the last page":            {caller: "admin", file: "list_tenants_page2", wantCode: codes.OK},
		"a tenant admin is denied": {caller: "tenant", file: "list_tenants_denied", wantCode: codes.PermissionDenied, wantMsg: "permission denied"},
		"a member is denied":       {caller: "member", file: "list_tenants_denied", wantCode: codes.PermissionDenied, wantMsg: "permission denied"},
	}
	api := startAdminAPI(t)
	tenants := adminv1.NewTenantServiceClient(api.conn)

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var req adminv1.ListTenantsRequest
			var want adminv1.ListTenantsResponse
			readCase(t, tc.file, &req, &want)

			got, err := tenants.ListTenants(as(t, api.tokens[tc.caller]), &req)

			if got := status.Convert(err); got.Code() != tc.wantCode || got.Message() != tc.wantMsg {
				t.Errorf("error = %v %q, want %v %q", got.Code(), got.Message(), tc.wantCode, tc.wantMsg)
			}
			if diff := diffProto(&want, got); diff != "" {
				t.Errorf("response (-want +got):\n%s", diff)
			}
		})
	}
}

// A call that fails answers with its code and no data.
func TestIntegrationListTenantsFailures(t *testing.T) {
	type listTenantsCase struct {
		caller string // "admin", "tenant" or "member"
		// connect returns the connection the call goes through
		connect  func(t *testing.T, api adminAPI) *grpc.ClientConn
		wantCode codes.Code
		wantMsg  string // the message of the error, empty when the call succeeds
	}
	tests := map[string]listTenantsCase{
		"OpenFGA is unreachable": {
			caller: "admin",
			connect: func(t *testing.T, api adminAPI) *grpc.ClientConn {
				down := api.fga
				down.APIURL = "http://127.0.0.1:1"
				return startAPI(t, api.url, down)
			},
			wantCode: codes.Unavailable,
			wantMsg:  "unavailable",
		},
		"the admin is deactivated after signing in": {
			caller: "admin",
			connect: func(t *testing.T, api adminAPI) *grpc.ClientConn {
				if _, err := api.db.Exec("UPDATE users SET status = 'deactivated' WHERE username = 'admin'"); err != nil {
					t.Fatal(err)
				}
				return api.conn
			},
			wantCode: codes.Unauthenticated,
			wantMsg:  "unauthenticated",
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			api := startAdminAPI(t)
			conn := tc.connect(t, api)

			got, err := adminv1.NewTenantServiceClient(conn).ListTenants(as(t, api.tokens[tc.caller]), &adminv1.ListTenantsRequest{})

			if e := status.Convert(err); e.Code() != tc.wantCode || e.Message() != tc.wantMsg {
				t.Errorf("error = %v %q, want %v %q", e.Code(), e.Message(), tc.wantCode, tc.wantMsg)
			}
			if diff := diffProto(&adminv1.ListTenantsResponse{}, got); diff != "" {
				t.Errorf("a failed call returned data (-want +got):\n%s", diff)
			}
		})
	}
}

func TestIntegrationGetTenant(t *testing.T) {
	type getTenantCase struct {
		caller   string // "admin", "tenant" or "member"
		file     string // case file with the request and the response
		wantCode codes.Code
		wantMsg  string // the message of the error, empty when the call succeeds
	}
	tests := map[string]getTenantCase{
		"a platform admin":                     {caller: "admin", file: "get_tenant", wantCode: codes.OK},
		"a tenant admin is denied":             {caller: "tenant", file: "get_tenant_denied", wantCode: codes.PermissionDenied, wantMsg: "permission denied"},
		"a member is denied":                   {caller: "member", file: "get_tenant_denied", wantCode: codes.PermissionDenied, wantMsg: "permission denied"},
		"a tenant admin is denied on unknown":  {caller: "tenant", file: "get_tenant_unknown", wantCode: codes.PermissionDenied, wantMsg: "permission denied"},
		"a member is denied on an unknown one": {caller: "member", file: "get_tenant_unknown", wantCode: codes.PermissionDenied, wantMsg: "permission denied"},
	}
	api := startAdminAPI(t)
	tenants := adminv1.NewTenantServiceClient(api.conn)

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var req adminv1.GetTenantRequest
			var want adminv1.GetTenantResponse
			readCase(t, tc.file, &req, &want)

			got, err := tenants.GetTenant(as(t, api.tokens[tc.caller]), &req)

			if got := status.Convert(err); got.Code() != tc.wantCode || got.Message() != tc.wantMsg {
				t.Errorf("error = %v %q, want %v %q", got.Code(), got.Message(), tc.wantCode, tc.wantMsg)
			}
			if diff := diffProto(&want, got); diff != "" {
				t.Errorf("response (-want +got):\n%s", diff)
			}
		})
	}
}
