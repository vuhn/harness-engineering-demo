package integration

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"google.golang.org/grpc"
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

// startRefusingWrites starts a second api over the same data whose OpenFGA
// answers every check and refuses every write. It counts the writes tried.
func startRefusingWrites(t *testing.T, api adminAPI) (*grpc.ClientConn, *atomic.Int32) {
	t.Helper()
	real, err := url.Parse(api.fga.APIURL)
	if err != nil {
		t.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(real)
	var writes atomic.Int32
	refusing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/write") {
			writes.Add(1)
			http.Error(w, `{"code":"validation_error"}`, http.StatusBadRequest)
			return
		}
		proxy.ServeHTTP(w, r)
	}))
	t.Cleanup(refusing.Close)
	broken := api.fga
	broken.APIURL = refusing.URL
	return startAPI(t, api.url, broken), &writes
}

// A write that OpenFGA refuses, after the check passed, leaves no row behind.
func TestIntegrationWriteFailureRollsBack(t *testing.T) {
	api := startAdminAPI(t)
	conn, writes := startRefusingWrites(t, api)

	_, err := adminv1.NewTenantServiceClient(conn).CreateTenant(as(t, api.tokens["admin"]),
		&adminv1.CreateTenantRequest{Name: "New", AdminUserId: alice})

	if status.Code(err) != codes.Unavailable || writes.Load() == 0 {
		t.Errorf("code = %v (%v), writes tried = %d, want Unavailable after a write", status.Code(err), err, writes.Load())
	}
	if got := count(t, api, "SELECT count(*) FROM tenants WHERE name = 'New'"); got != 0 {
		t.Errorf("tenants = %d, want 0", got)
	}
}

func TestIntegrationRenameTenant(t *testing.T) {
	api := startAdminAPI(t)
	tenants := adminv1.NewTenantServiceClient(api.conn)
	id := newTenant(t, api, "Before")

	res, err := tenants.RenameTenant(as(t, api.tokens["admin"]), &adminv1.RenameTenantRequest{TenantId: id, Name: "Acme"})
	_, denied := tenants.RenameTenant(as(t, api.tokens["tenant"]), &adminv1.RenameTenantRequest{TenantId: id, Name: "Mine"})
	_, unknown := tenants.RenameTenant(as(t, api.tokens["admin"]), &adminv1.RenameTenantRequest{TenantId: unknownID, Name: "X"})

	// a name may repeat: Acme of the fixtures keeps its own
	if err != nil || res.GetTenant().GetName() != "Acme" || res.GetTenant().GetMemberCount() != 1 {
		t.Errorf("rename = %v, %v", res, err)
	}
	if status.Code(denied) != codes.PermissionDenied || status.Code(unknown) != codes.NotFound {
		t.Errorf("denied = %v, unknown = %v", denied, unknown)
	}
	if got := count(t, api, "SELECT count(*) FROM tenants WHERE name = 'Acme'"); got != 2 {
		t.Errorf("tenants named Acme = %d, want 2", got)
	}
}

// The switch takes effect on the next check, in that tenant only.
func TestIntegrationSetTenantAssistant(t *testing.T) {
	api := startAdminAPI(t)
	tenants := adminv1.NewTenantServiceClient(api.conn)
	id, other := newTenant(t, api, "One"), newTenant(t, api, "Two")
	set := func(caller string, enabled bool) codes.Code {
		_, err := tenants.SetTenantAssistant(as(t, api.tokens[caller]),
			&adminv1.SetTenantAssistantRequest{TenantId: id, Enabled: enabled})
		return status.Code(err)
	}

	if got := set("member", true); got != codes.PermissionDenied || allows(t, api, alice, id, webSearch) {
		t.Errorf("a member switched it: %v", got)
	}
	for range 2 { // repeating succeeds
		if got := set("admin", true); got != codes.OK {
			t.Fatalf("on = %v", got)
		}
	}
	if !allows(t, api, alice, id, webSearch) || allows(t, api, alice, other, webSearch) {
		t.Errorf("after on: want the tool in this tenant only")
	}
	if got := set("admin", false); got != codes.OK || allows(t, api, alice, id, webSearch) {
		t.Errorf("off = %v, tool allowed = %v", got, allows(t, api, alice, id, webSearch))
	}
}

func TestIntegrationSuspendReactivateDeleteTenant(t *testing.T) {
	api := startAdminAPI(t)
	tenants := adminv1.NewTenantServiceClient(api.conn)
	id, other := newTenant(t, api, "One"), newTenant(t, api, "Two")
	admin := as(t, api.tokens["admin"])

	for _, caller := range []string{"tenant", "member"} {
		ctx := as(t, api.tokens[caller])
		_, suspend := tenants.SuspendTenant(ctx, &adminv1.SuspendTenantRequest{TenantId: id})
		_, reactivate := tenants.ReactivateTenant(ctx, &adminv1.ReactivateTenantRequest{TenantId: id})
		_, remove := tenants.DeleteTenant(ctx, &adminv1.DeleteTenantRequest{TenantId: id, ConfirmName: "One"})
		for _, err := range []error{suspend, reactivate, remove} {
			if status.Code(err) != codes.PermissionDenied {
				t.Errorf("%s: %v, want PermissionDenied", caller, err)
			}
		}
	}
	for range 2 { // repeating succeeds
		res, err := tenants.SuspendTenant(admin, &adminv1.SuspendTenantRequest{TenantId: id})
		if err != nil || res.GetTenant().GetStatus() != "suspended" {
			t.Fatalf("suspend = %v, %v", res, err)
		}
	}
	if allows(t, api, alice, id, profileView) || !allows(t, api, alice, other, profileView) {
		t.Errorf("suspended: want this tenant denied and the other allowed")
	}
	// platform actions still work on it
	if _, err := tenants.RenameTenant(admin, &adminv1.RenameTenantRequest{TenantId: id, Name: "Held"}); err != nil {
		t.Errorf("rename while suspended: %v", err)
	}
	for range 2 {
		res, err := tenants.ReactivateTenant(admin, &adminv1.ReactivateTenantRequest{TenantId: id})
		if err != nil || res.GetTenant().GetStatus() != "active" || res.GetTenant().GetMemberCount() != 1 {
			t.Fatalf("reactivate = %v, %v", res, err)
		}
	}
	if !allows(t, api, alice, id, profileView) {
		t.Errorf("reactivated: want access back")
	}

	_, wrong := tenants.DeleteTenant(admin, &adminv1.DeleteTenantRequest{TenantId: id, ConfirmName: "held"})
	if status.Code(wrong) != codes.InvalidArgument || !allows(t, api, alice, id, profileView) {
		t.Errorf("wrong name = %v, want nothing changed", wrong)
	}
	if _, err := tenants.DeleteTenant(admin, &adminv1.DeleteTenantRequest{TenantId: id, ConfirmName: "Held"}); err != nil {
		t.Fatal(err)
	}
	_, again := tenants.DeleteTenant(admin, &adminv1.DeleteTenantRequest{TenantId: id, ConfirmName: "Held"})
	_, view := tenants.GetTenant(admin, &adminv1.GetTenantRequest{TenantId: id})
	_, back := tenants.ReactivateTenant(admin, &adminv1.ReactivateTenantRequest{TenantId: id})
	for _, err := range []error{again, view, back} {
		if status.Code(err) != codes.NotFound {
			t.Errorf("after delete: %v, want NotFound", err)
		}
	}
	if allows(t, api, alice, id, profileView) || !allows(t, api, alice, other, profileView) {
		t.Errorf("deleted: want this tenant denied and the other allowed")
	}
	// soft delete: no row is removed
	if got := count(t, api, "SELECT count(*) FROM tenants t JOIN tenant_memberships m ON m.tenant_id = t.id "+
		"WHERE t.id = $1 AND t.status = 'deleted' AND t.deleted_at IS NOT NULL", id); got != 1 {
		t.Errorf("rows kept = %d, want 1", got)
	}
}

// However suspends and reactivations interleave, Postgres and OpenFGA agree.
func TestIntegrationSuspendReactivateConcurrent(t *testing.T) {
	api := startAdminAPI(t)
	tenants := adminv1.NewTenantServiceClient(api.conn)
	id := newTenant(t, api, "One")
	admin := as(t, api.tokens["admin"])

	for range 5 {
		var group sync.WaitGroup
		for range 4 {
			group.Go(func() {
				if _, err := tenants.SuspendTenant(admin, &adminv1.SuspendTenantRequest{TenantId: id}); err != nil {
					t.Error(err)
				}
			})
			group.Go(func() {
				if _, err := tenants.ReactivateTenant(admin, &adminv1.ReactivateTenantRequest{TenantId: id}); err != nil {
					t.Error(err)
				}
			})
		}
		group.Wait()

		active := count(t, api, "SELECT count(*) FROM tenants WHERE id = $1 AND status = 'active'", id) == 1
		if got := allows(t, api, alice, id, profileView); got != active {
			t.Fatalf("OpenFGA allows = %v, Postgres active = %v", got, active)
		}
	}
}
