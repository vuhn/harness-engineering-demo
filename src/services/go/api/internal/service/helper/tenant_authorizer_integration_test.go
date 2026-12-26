package helper_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/jwt"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/openfga"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/openfga/openfgatest"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/postgres"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/postgres/postgrestest"
	"github.com/vuhn/harness-engineering-demo/api/internal/service/helper"
)

// The authorizer over a real Postgres and OpenFGA, for a key on the tenant. Keys
// on items are covered end to end by tests/integration.
func TestIntegrationTenantAuthorizer(t *testing.T) {
	const (
		user      = "00000001-0000-4000-8000-00000000000"
		admin     = user + "1" // a platform admin, in no tenant
		alice     = user + "2" // tenant_admin of Acme, member of Globex
		bob       = user + "3" // member of Acme
		david     = user + "5" // member of Acme and Initech, deactivated below
		tenant    = "00000002-0000-4000-8000-00000000000"
		acme      = tenant + "1"
		globex    = tenant + "2" // suspended below; its tuples are left as if active
		initech   = tenant + "3" // deleted below, the same
		noTenant  = "00000002-0000-4000-8000-0000000000ff"
		edit      = model.Permission("tenant.member.edit")
		view      = model.PermissionTenantProfileView
		secret    = "a secret of at least thirty-two bytes"
		wrongOnes = "another secret of thirty-two bytes, or more"
	)
	ctx := context.Background()
	url := postgrestest.NewDatabase(t, "../../../migrations")
	postgrestest.Seed(t, url, "../../../seeds")
	pool, err := postgres.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	for _, statement := range []string{
		"UPDATE users SET status = 'deactivated' WHERE id = '" + david + "'",
		"UPDATE tenants SET status = 'suspended' WHERE id = '" + globex + "'",
		"UPDATE tenants SET status = 'deleted', deleted_at = now() WHERE id = '" + initech + "'",
	} {
		if _, err := pool.Exec(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	dsl, err := os.ReadFile("../../../openfga/model.fga")
	if err != nil {
		t.Fatal(err)
	}
	store := openfgatest.NewStore(t, string(dsl))
	fga, err := openfga.NewClient(store)
	if err != nil {
		t.Fatal(err)
	}
	writes := []model.AccessTuple{{UserID: admin, Relation: model.RelationPlatformAdmin, Object: model.PlatformObject}}
	for _, id := range []string{acme, globex, initech} {
		object := model.Object{Type: model.ObjectTenant, ID: id}
		writes = append(writes,
			model.AccessTuple{EveryUser: true, Relation: model.RelationActive, Object: object},
			model.AccessTuple{UserID: alice, Relation: model.RelationTenantAdmin, Object: object},
			model.AccessTuple{UserID: david, Relation: model.RelationTenantAdmin, Object: object})
	}
	writes = append(writes, model.AccessTuple{UserID: bob, Relation: model.RelationMember, Object: model.Object{Type: model.ObjectTenant, ID: acme}})
	if err := openfga.NewAccessWriter(fga).Apply(ctx, model.AccessChange{Writes: writes}); err != nil {
		t.Fatal(err)
	}
	store.APIURL = "http://127.0.0.1:1"
	down, err := openfga.NewClient(store)
	if err != nil {
		t.Fatal(err)
	}

	type authorizeCase struct {
		caller     string
		secret     string
		tenant     string
		permission model.Permission
		access     *openfga.AccessChecker
		wantID     string
		wantErr    error
	}
	up, unreachable := openfga.NewAccessChecker(fga), openfga.NewAccessChecker(down)
	tests := map[string]authorizeCase{
		"a tenant admin edits":              {caller: alice, secret: secret, tenant: acme, permission: edit, access: up, wantID: alice},
		"a member views":                    {caller: bob, secret: secret, tenant: acme, permission: view, access: up, wantID: bob},
		"a member may not edit":             {caller: bob, secret: secret, tenant: acme, permission: edit, access: up, wantErr: apperror.ErrPermissionDenied},
		"a platform admin is an outsider":   {caller: admin, secret: secret, tenant: acme, permission: edit, access: up, wantErr: apperror.ErrNotFound},
		"an outsider may not view":          {caller: admin, secret: secret, tenant: acme, permission: view, access: up, wantErr: apperror.ErrNotFound},
		"a member of another tenant":        {caller: bob, secret: secret, tenant: globex, permission: view, access: up, wantErr: apperror.ErrNotFound},
		"a suspended tenant":                {caller: alice, secret: secret, tenant: globex, permission: view, access: up, wantErr: apperror.ErrNotFound},
		"a deleted tenant":                  {caller: alice, secret: secret, tenant: initech, permission: view, access: up, wantErr: apperror.ErrNotFound},
		"an unknown tenant":                 {caller: alice, secret: secret, tenant: noTenant, permission: view, access: up, wantErr: apperror.ErrNotFound},
		"a deactivated user":                {caller: david, secret: secret, tenant: acme, permission: view, access: up, wantErr: apperror.ErrUnauthenticated},
		"a token signed by someone else":    {caller: alice, secret: wrongOnes, tenant: acme, permission: view, access: up, wantErr: apperror.ErrUnauthenticated},
		"OpenFGA is down":                   {caller: alice, secret: secret, tenant: acme, permission: view, access: unreachable, wantErr: apperror.ErrUnavailable},
		"OpenFGA is down, a tenant unknown": {caller: alice, secret: secret, tenant: noTenant, permission: view, access: unreachable, wantErr: apperror.ErrNotFound},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			issued, err := jwt.NewTokenIssuer([]byte(tc.secret), "test", time.Hour, time.Now).IssueToken(ctx, tc.caller)
			if err != nil {
				t.Fatal(err)
			}
			callers := helper.NewTokenCallerIdentifier(jwt.NewTokenVerifier([]byte(secret), "test", time.Now), postgres.NewUserRepository(pool))
			authorizer := helper.NewTenantPermissionAuthorizer(callers, postgres.NewTenantRepository(pool), postgres.NewItemRepository(pool), tc.access)

			id, err := authorizer.AuthorizeTenant(ctx, issued.Value, tc.tenant, tc.permission)

			if id != tc.wantID || !errors.Is(err, tc.wantErr) {
				t.Errorf("AuthorizeTenant = %q, %v, want %q, %v", id, err, tc.wantID, tc.wantErr)
			}
		})
	}
}
