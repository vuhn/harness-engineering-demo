package integration

import (
	"slices"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
)

func TestIntegrationListTenants(t *testing.T) {
	api := startAdminAPI(t)
	tenants := adminv1.NewTenantServiceClient(api.conn)

	res, err := tenants.ListTenants(as(t, api.admin), &adminv1.ListTenantsRequest{PageSize: 2})
	if err != nil {
		t.Fatal(err)
	}
	next, err := tenants.ListTenants(as(t, api.admin), &adminv1.ListTenantsRequest{PageSize: 2, PageToken: res.GetNextPageToken()})
	if err != nil {
		t.Fatal(err)
	}
	got := append(summaries(res.GetTenants()), summaries(next.GetTenants())...)
	if want := []string{"Acme 1/5", "Globex 1/5", "Initech 1/4"}; !slices.Equal(got, want) || next.GetNextPageToken() != "" {
		t.Errorf("tenants = %q, last token %q, want %q", got, next.GetNextPageToken(), want)
	}

	for _, token := range []string{api.tenant, api.member} {
		if _, err := tenants.ListTenants(as(t, token), &adminv1.ListTenantsRequest{}); status.Code(err) != codes.PermissionDenied {
			t.Errorf("a tenant user got %v, want PermissionDenied", err)
		}
	}

	down := api.fga
	down.APIURL = "http://127.0.0.1:1"
	_, err = adminv1.NewTenantServiceClient(startAPI(t, api.url, down)).ListTenants(as(t, api.admin), &adminv1.ListTenantsRequest{})
	if status.Code(err) != codes.Unavailable {
		t.Errorf("with OpenFGA unreachable got %v, want Unavailable", err)
	}

	// a deactivated admin's token is refused on the next request
	if _, err := api.db.Exec("UPDATE users SET status = 'deactivated' WHERE username = 'admin'"); err != nil {
		t.Fatal(err)
	}
	_, err = tenants.ListTenants(as(t, api.admin), &adminv1.ListTenantsRequest{})
	if status.Code(err) != codes.Unauthenticated {
		t.Errorf("a deactivated admin got %v, want Unauthenticated", err)
	}
}

func TestIntegrationGetTenant(t *testing.T) {
	api := startAdminAPI(t)
	tenants := adminv1.NewTenantServiceClient(api.conn)
	const acme = "00000002-0000-4000-8000-000000000001"

	res, err := tenants.GetTenant(as(t, api.admin), &adminv1.GetTenantRequest{TenantId: acme})

	if err != nil || res.GetTenant().GetName() != "Acme" || res.GetTenant().GetMemberCount() != 5 || !res.GetAssistantEnabled() {
		t.Errorf("GetTenant = %v, %v", res, err)
	}
	for _, token := range []string{api.tenant, api.member} {
		for _, id := range []string{acme, "00000002-0000-4000-8000-0000000000ff"} {
			if _, err := tenants.GetTenant(as(t, token), &adminv1.GetTenantRequest{TenantId: id}); status.Code(err) != codes.PermissionDenied {
				t.Errorf("a tenant user got %v for %s, want PermissionDenied", err, id)
			}
		}
	}
}
