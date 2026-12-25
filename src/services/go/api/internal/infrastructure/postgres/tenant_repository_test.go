package postgres_test

import (
	"context"
	"maps"
	"slices"
	"testing"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/postgres"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/postgres/postgrestest"
)

const (
	acmeID    = "00000002-0000-4000-8000-000000000001"
	globexID  = "00000002-0000-4000-8000-000000000002"
	initechID = "00000002-0000-4000-8000-000000000003"
)

func TestIntegrationTenantRepository(t *testing.T) {
	type listCase struct {
		params model.ListTenantsParams
		want   []string
	}
	url := postgrestest.NewDatabase(t, "../../../migrations")
	postgrestest.Seed(t, url, "../../../seeds")
	pool, err := postgres.Open(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	// a second "acme" sorts by ID, a suspended and a deleted tenant test the filters
	for _, statement := range []string{
		"INSERT INTO tenants (id, name) VALUES ('00000002-0000-4000-8000-000000000004', 'acme')",
		"UPDATE tenants SET status = 'suspended' WHERE id = '" + globexID + "'",
		"INSERT INTO tenants (id, name, status, deleted_at) VALUES ('00000002-0000-4000-8000-000000000005', 'Bravo', 'deleted', now())",
	} {
		if _, err := pool.Exec(context.Background(), statement); err != nil {
			t.Fatal(err)
		}
	}
	repository := postgres.NewTenantRepository(pool)

	tests := map[string]listCase{
		"by name ignoring case, then id, without deleted": {params: model.ListTenantsParams{Limit: 10},
			want: []string{"Acme active", "acme active", "Globex suspended", "Initech active"}},
		"the limit": {params: model.ListTenantsParams{Limit: 1}, want: []string{"Acme active"}},
		"after a cursor, between equal names": {params: model.ListTenantsParams{Limit: 1,
			After: model.TenantCursor{Name: "Acme", ID: acmeID}}, want: []string{"acme active"}},
		"one status": {params: model.ListTenantsParams{Limit: 10, Status: model.TenantSuspended}, want: []string{"Globex suspended"}},
		"one status after a cursor": {params: model.ListTenantsParams{Limit: 10, Status: model.TenantActive,
			After: model.TenantCursor{Name: "acme", ID: "00000002-0000-4000-8000-000000000004"}}, want: []string{"Initech active"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			tenants, err := repository.ListTenants(context.Background(), tc.params)

			var got []string
			for _, tenant := range tenants {
				got = append(got, tenant.Name+" "+string(tenant.Status))
			}
			if err != nil || !slices.Equal(got, tc.want) {
				t.Errorf("ListTenants = %q, %v, want %q", got, err, tc.want)
			}
		})
	}

	// custom members are members; a tenant without members is left out
	counts, err := repository.CountMembers(context.Background(), []string{acmeID, initechID, "00000002-0000-4000-8000-000000000004"})
	want := map[string]model.MemberCounts{acmeID: {Admins: 1, Members: 5}, initechID: {Admins: 1, Members: 4}}
	if err != nil || !maps.Equal(counts, want) {
		t.Errorf("CountMembers = %v, %v, want %v", counts, err, want)
	}
}

func TestIntegrationFindTenant(t *testing.T) {
	type findCase struct {
		id            string
		wantName      string // empty for no tenant
		wantAssistant bool
	}
	url := postgrestest.NewDatabase(t, "../../../migrations")
	postgrestest.Seed(t, url, "../../../seeds")
	pool, err := postgres.Open(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	for _, statement := range []string{
		"UPDATE tenant_features SET enabled = false WHERE tenant_id = '" + globexID + "'",
		"DELETE FROM tenant_features WHERE tenant_id = '" + initechID + "'",
		"INSERT INTO tenants (id, name, status, deleted_at) VALUES ('00000002-0000-4000-8000-000000000005', 'Bravo', 'deleted', now())",
	} {
		if _, err := pool.Exec(context.Background(), statement); err != nil {
			t.Fatal(err)
		}
	}
	repository := postgres.NewTenantRepository(pool)

	tests := map[string]findCase{
		"switched on":  {id: acmeID, wantName: "Acme", wantAssistant: true},
		"switched off": {id: globexID, wantName: "Globex"},
		"no switch":    {id: initechID, wantName: "Initech"},
		"deleted":      {id: "00000002-0000-4000-8000-000000000005"},
		"unknown":      {id: "00000002-0000-4000-8000-0000000000ff"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			tenant, err := repository.FindTenant(context.Background(), tc.id)
			assistant, switchErr := repository.AssistantEnabled(context.Background(), tc.id)

			var got string
			if tenant != nil {
				got = tenant.Name
			}
			if err != nil || switchErr != nil || got != tc.wantName || assistant != tc.wantAssistant {
				t.Errorf("tenant %q %v, assistant %v %v", got, err, assistant, switchErr)
			}
		})
	}
}

func TestIntegrationListActiveTenantsOfUser(t *testing.T) {
	type listCase struct {
		params model.ListUserTenantsParams
		want   []string
	}
	const (
		alice    = "00000001-0000-4000-8000-000000000002" // tenant_admin of Acme, member of Globex
		david    = "00000001-0000-4000-8000-000000000005" // a custom role in Acme, member of Initech
		admin    = "00000001-0000-4000-8000-000000000001" // in no tenant
		lowAcme  = "00000002-0000-4000-8000-000000000004"
		deleted  = "00000002-0000-4000-8000-000000000005"
		suspends = "UPDATE tenants SET status = 'suspended' WHERE id = '" + initechID + "'"
	)
	url := postgrestest.NewDatabase(t, "../../../migrations")
	postgrestest.Seed(t, url, "../../../seeds")
	pool, err := postgres.Open(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	for _, statement := range []string{
		suspends,
		"INSERT INTO tenants (id, name) VALUES ('" + lowAcme + "', 'acme')",
		"INSERT INTO tenants (id, name, status, deleted_at) VALUES ('" + deleted + "', 'Bravo', 'deleted', now())",
		"INSERT INTO tenant_memberships (tenant_id, user_id, role) VALUES ('" + lowAcme + "', '" + alice + "', 'member'), " +
			"('" + deleted + "', '" + alice + "', 'member')",
	} {
		if _, err := pool.Exec(context.Background(), statement); err != nil {
			t.Fatal(err)
		}
	}
	repository := postgres.NewTenantRepository(pool)

	tests := map[string]listCase{
		"by name ignoring case, then id, without deleted": {params: model.ListUserTenantsParams{UserID: alice, Limit: 10},
			want: []string{acmeID + " Acme active tenant_admin", lowAcme + " acme active member", globexID + " Globex active member"}},
		"the limit": {params: model.ListUserTenantsParams{UserID: alice, Limit: 1}, want: []string{acmeID + " Acme active tenant_admin"}},
		"after a cursor, between equal names": {params: model.ListUserTenantsParams{UserID: alice, Limit: 1,
			After: model.TenantCursor{Name: "Acme", ID: acmeID}}, want: []string{lowAcme + " acme active member"}},
		"without suspended": {params: model.ListUserTenantsParams{UserID: david, Limit: 10}, want: []string{acmeID + " Acme active custom"}},
		"in no tenant":      {params: model.ListUserTenantsParams{UserID: admin, Limit: 10}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			memberships, err := repository.ListActiveTenantsOfUser(context.Background(), tc.params)

			var got []string
			for _, m := range memberships {
				got = append(got, m.TenantID+" "+m.TenantName+" "+string(m.TenantStatus)+" "+string(m.Role))
			}
			if err != nil || !slices.Equal(got, tc.want) {
				t.Errorf("ListActiveTenantsOfUser = %q, %v, want %q", got, err, tc.want)
			}
		})
	}
}
