package integration

import (
	"context"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/openfga"
	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
)

// More of the base fixtures.
const (
	bob = "00000001-0000-4000-8000-000000000003"
	// no record has this ID
	unknownID = "00000009-0000-4000-8000-000000000009"
)

// allows reports whether OpenFGA lets the user do key in the tenant.
func allows(t *testing.T, api adminAPI, userID, tenantID string, key model.Permission) bool {
	t.Helper()
	client, err := openfga.NewClient(api.fga)
	if err != nil {
		t.Fatal(err)
	}
	allowed, err := openfga.NewAccessChecker(client).Check(context.Background(), userID, key,
		model.Object{Type: model.ObjectTenant, ID: tenantID})
	if err != nil {
		t.Fatal(err)
	}
	return allowed
}

// count is the number the query answers.
func count(t *testing.T, api adminAPI, query string, args ...any) int {
	t.Helper()
	var n int
	if err := api.db.QueryRow(query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// newTenant is a tenant created through the API, with alice as its admin.
func newTenant(t *testing.T, api adminAPI, name string) string {
	t.Helper()
	res, err := adminv1.NewTenantServiceClient(api.conn).CreateTenant(as(t, api.tokens["admin"]),
		&adminv1.CreateTenantRequest{Name: name, AdminUserId: alice})
	if err != nil {
		t.Fatal(err)
	}
	return res.GetTenant().GetId()
}

const (
	profileView = model.Permission("tenant.profile.view")
	invite      = model.Permission("tenant.member.invite")
	webSearch   = model.Permission("tenant.tool.web_search.use")
)

func TestIntegrationCreateTenant(t *testing.T) {
	type createCase struct {
		caller   string
		req      *adminv1.CreateTenantRequest
		wantCode codes.Code
		// wantTenants is how many tenants of the name exist afterwards
		wantTenants int
	}
	tests := map[string]createCase{
		"a platform admin": {caller: "admin", req: &adminv1.CreateTenantRequest{Name: "New", AdminUserId: alice}, wantCode: codes.OK, wantTenants: 1},
		"a tenant admin":   {caller: "tenant", req: &adminv1.CreateTenantRequest{Name: "New", AdminUserId: alice}, wantCode: codes.PermissionDenied},
		"a member":         {caller: "member", req: &adminv1.CreateTenantRequest{Name: "New", AdminUserId: alice}, wantCode: codes.PermissionDenied},
		"unknown user":     {caller: "admin", req: &adminv1.CreateTenantRequest{Name: "New", AdminUserId: unknownID}, wantCode: codes.NotFound},
		"deactivated user": {caller: "admin", req: &adminv1.CreateTenantRequest{Name: "New", AdminUserId: david}, wantCode: codes.FailedPrecondition},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			api := startAdminAPI(t)

			res, err := adminv1.NewTenantServiceClient(api.conn).CreateTenant(as(t, api.tokens[tc.caller]), tc.req)

			if status.Code(err) != tc.wantCode {
				t.Errorf("code = %v, want %v (%v)", status.Code(err), tc.wantCode, err)
			}
			if got := count(t, api, "SELECT count(*) FROM tenants WHERE name = $1", tc.req.GetName()); got != tc.wantTenants {
				t.Errorf("tenants = %d, want %d", got, tc.wantTenants)
			}
			// the root item, its closure row and the first member come with it
			if got := count(t, api, "SELECT count(*) FROM document_item_paths p JOIN document_items i ON i.tenant_id = p.tenant_id "+
				"AND i.id = p.descendant_id AND i.kind = 'root' JOIN tenants t ON t.id = i.tenant_id "+
				"JOIN tenant_memberships m ON m.tenant_id = t.id AND m.role = 'tenant_admin' WHERE t.name = $1",
				tc.req.GetName()); got != tc.wantTenants {
				t.Errorf("complete tenants = %d, want %d", got, tc.wantTenants)
			}
			id := res.GetTenant().GetId()
			if tc.wantTenants == 1 && (!allows(t, api, alice, id, invite) || allows(t, api, alice, id, webSearch) || allows(t, api, bob, id, profileView)) {
				t.Errorf("access of the new tenant is wrong")
			}
		})
	}
}

// OpenFGA that does not answer leaves nothing behind: the check fails first, and
// a failed write rolls the rows back (the service tests cover that order).
func TestIntegrationWriteFailureRollsBack(t *testing.T) {
	api := startAdminAPI(t)
	down := api.fga
	// a model that does not exist: checks and writes are both refused
	down.ModelID = "01ARZ3NDEKTSV4RRFFQ69G5FAV"
	conn := startAPI(t, api.url, down)

	_, err := adminv1.NewTenantServiceClient(conn).CreateTenant(as(t, api.tokens["admin"]),
		&adminv1.CreateTenantRequest{Name: "New", AdminUserId: alice})

	if status.Code(err) != codes.Unavailable {
		t.Errorf("code = %v, want Unavailable (%v)", status.Code(err), err)
	}
	if got := count(t, api, "SELECT count(*) FROM tenants WHERE name = 'New'"); got != 0 {
		t.Errorf("tenants = %d, want 0", got)
	}
}
