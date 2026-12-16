package postgres_test

import (
	"context"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/postgres"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/postgres/postgrestest"
)

// newUserRepository works on a seeded throwaway database with a few names that
// test the search and the order.
func newUserRepository(t *testing.T) (*postgres.UserRepository, *pgxpool.Pool) {
	t.Helper()
	url := postgrestest.NewDatabase(t, "../../../migrations")
	postgrestest.Seed(t, url, "../../../seeds")
	pool, err := postgres.Open(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	_, err = pool.Exec(context.Background(), `INSERT INTO users (id, username, display_name, password_hash, status) VALUES
		('00000001-0000-4000-8000-0000000000a1', 'Zed_1', '100% Zed', 'x', 'deactivated'),
		('00000001-0000-4000-8000-0000000000a2', 'zedx1', 'Back\slash', 'x', 'active')`)
	if err != nil {
		t.Fatal(err)
	}
	return postgres.NewUserRepository(pool), pool
}

func TestIntegrationListUsers(t *testing.T) {
	type listCase struct {
		params model.ListUsersParams
		want   []string // username, with " *" for a platform admin
	}
	repository, _ := newUserRepository(t)
	yes, no := true, false

	tests := map[string]listCase{
		"by username ignoring case":  {params: model.ListUsersParams{Limit: 3}, want: []string{"admin *", "alice", "bob"}},
		"after a username":           {params: model.ListUsersParams{Limit: 2, AfterUsername: "ADMIN"}, want: []string{"alice", "bob"}},
		"the deactivated are listed": {params: model.ListUsersParams{Limit: 10, AfterUsername: "liam"}, want: []string{"Zed_1", "zedx1"}},
		"admins only":                {params: model.ListUsersParams{Limit: 10, PlatformAdmin: &yes}, want: []string{"admin *"}},
		"admins after the last":      {params: model.ListUsersParams{Limit: 10, PlatformAdmin: &yes, AfterUsername: "admin"}},
		"the others only":            {params: model.ListUsersParams{Limit: 2, PlatformAdmin: &no}, want: []string{"alice", "bob"}},
		"part of a username":         {params: model.ListUsersParams{Limit: 10, Query: "LIC"}, want: []string{"alice"}},
		"part of a display name":     {params: model.ListUsersParams{Limit: 10, Query: "0% z"}, want: []string{"Zed_1"}},
		"an underscore is literal":   {params: model.ListUsersParams{Limit: 10, Query: "d_1"}, want: []string{"Zed_1"}},
		"a percent is literal":       {params: model.ListUsersParams{Limit: 10, Query: "%"}, want: []string{"Zed_1"}},
		"a backslash is literal":     {params: model.ListUsersParams{Limit: 10, Query: `k\s`}, want: []string{"zedx1"}},
		"a term after a username":    {params: model.ListUsersParams{Limit: 10, Query: "zed", AfterUsername: "zed_1"}, want: []string{"zedx1"}},
		"a term among admins":        {params: model.ListUsersParams{Limit: 10, Query: "adm", PlatformAdmin: &yes}, want: []string{"admin *"}},
		"a term among the others":    {params: model.ListUsersParams{Limit: 10, Query: "adm", PlatformAdmin: &no}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			users, err := repository.ListUsers(context.Background(), tc.params)

			var got []string
			for _, u := range users {
				if u.PasswordHash != "" || u.ID == "" || u.DisplayName == "" || u.Status == "" || u.CreatedAt.IsZero() {
					t.Errorf("user = %+v", u)
				}
				if u.PlatformAdmin {
					u.Username += " *"
				}
				got = append(got, u.Username)
			}
			if err != nil || !slices.Equal(got, tc.want) {
				t.Errorf("ListUsers = %q, %v, want %q", got, err, tc.want)
			}
		})
	}
}

func TestIntegrationViewUser(t *testing.T) {
	type viewCase struct {
		id        string
		wantName  string // username, empty for no user
		wantAdmin bool
		want      []string // "tenant status role"
	}
	repository, _ := newUserRepository(t)

	tests := map[string]viewCase{
		"a platform admin": {id: "00000001-0000-4000-8000-000000000001", wantName: "admin", wantAdmin: true},
		"a member of two": {id: "00000001-0000-4000-8000-000000000002", wantName: "alice",
			want: []string{"Acme active tenant_admin", "Globex active member"}},
		"deactivated": {id: "00000001-0000-4000-8000-0000000000a1", wantName: "Zed_1"},
		"unknown":     {id: "00000001-0000-4000-8000-0000000000ff"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			user, err := repository.FindUserProfile(context.Background(), tc.id)
			memberships, listErr := repository.ListUserMemberships(context.Background(), tc.id)

			var got model.User
			if user != nil {
				got = *user
			}
			var tenants []string
			for _, m := range memberships {
				tenants = append(tenants, m.TenantName+" "+string(m.TenantStatus)+" "+string(m.Role))
			}
			if err != nil || listErr != nil || got.Username != tc.wantName || got.PlatformAdmin != tc.wantAdmin ||
				got.PasswordHash != "" || !slices.Equal(tenants, tc.want) {
				t.Errorf("user %+v %v, tenants %q %v", got, err, tenants, listErr)
			}
		})
	}
}

func TestIntegrationCreateUser(t *testing.T) {
	repository, _ := newUserRepository(t)
	ctx := context.Background()
	params := model.CreateUserParams{Username: "Nora", DisplayName: "Nora N", PasswordHash: "h"}

	created, err := repository.CreateUser(ctx, params)
	if err != nil || created == nil || created.ID == "" || created.Username != "Nora" || created.DisplayName != "Nora N" ||
		created.Status != model.UserActive || created.CreatedAt.IsZero() {
		t.Fatalf("CreateUser = %+v, %v", created, err)
	}
	// sign-in reads what was written
	found, err := repository.FindUser(ctx, "nora")
	if err != nil || found == nil || found.ID != created.ID || found.PasswordHash != "h" {
		t.Errorf("FindUser = %+v, %v", found, err)
	}
	for _, taken := range []string{"Nora", "NORA", "Alice"} {
		params.Username = taken
		if user, err := repository.CreateUser(ctx, params); user != nil || err != nil {
			t.Errorf("CreateUser(%q) = %+v, %v, want nil, nil", taken, user, err)
		}
	}
}

func TestIntegrationRenameUser(t *testing.T) {
	repository, _ := newUserRepository(t)
	ctx := context.Background()
	const admin = "00000001-0000-4000-8000-000000000001"

	renamed, err := repository.RenameUser(ctx, admin, "Root")
	if err != nil || renamed == nil || renamed.Username != "admin" || renamed.DisplayName != "Root" ||
		renamed.Status != model.UserActive || !renamed.PlatformAdmin || renamed.PasswordHash != "" {
		t.Fatalf("RenameUser = %+v, %v", renamed, err)
	}
	found, err := repository.FindUserProfile(ctx, admin)
	if err != nil || found == nil || found.DisplayName != "Root" {
		t.Errorf("FindUserProfile = %+v, %v", found, err)
	}
	if user, err := repository.RenameUser(ctx, "00000001-0000-4000-8000-0000000000ff", "X"); user != nil || err != nil {
		t.Errorf("unknown = %+v, %v, want nil, nil", user, err)
	}
}

// By tenant name, not ID, and a suspended tenant is still a membership.
func TestIntegrationUserMembershipsOrderAndStatus(t *testing.T) {
	repository, pool := newUserRepository(t)
	ctx := context.Background()
	for _, statement := range []string{
		"UPDATE tenants SET name = 'zeta' WHERE id = '" + acmeID + "'",
		"UPDATE tenants SET status = 'suspended' WHERE id = '" + globexID + "'",
	} {
		if _, err := pool.Exec(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}

	memberships, err := repository.ListUserMemberships(ctx, "00000001-0000-4000-8000-000000000002")

	var got []string
	for _, m := range memberships {
		got = append(got, m.TenantName+" "+string(m.TenantStatus))
	}
	if want := []string{"Globex suspended", "zeta active"}; err != nil || !slices.Equal(got, want) {
		t.Errorf("memberships = %q, %v, want %q", got, err, want)
	}
}

// A deactivated user can be renamed: only the name and updated_at change.
func TestIntegrationRenameDeactivatedUser(t *testing.T) {
	repository, pool := newUserRepository(t)
	ctx := context.Background()
	const zed = "00000001-0000-4000-8000-0000000000a1"
	if _, err := pool.Exec(ctx, "UPDATE users SET updated_at = now() - interval '1 day' WHERE id = $1", zed); err != nil {
		t.Fatal(err)
	}

	user, err := repository.RenameUser(ctx, zed, "Zed Renamed")

	if err != nil || user == nil || user.DisplayName != "Zed Renamed" || user.Status != model.UserDeactivated {
		t.Fatalf("RenameUser = %+v, %v", user, err)
	}
	var unchanged bool
	err = pool.QueryRow(ctx, "SELECT username = 'Zed_1' AND password_hash = 'x' AND status = 'deactivated' "+
		"AND updated_at > now() - interval '1 hour' FROM users WHERE id = $1", zed).Scan(&unchanged)
	if err != nil || !unchanged {
		t.Errorf("row kept and updated_at moved = %v, %v", unchanged, err)
	}
}

func TestIntegrationSetUserStatus(t *testing.T) {
	repository, _ := newUserRepository(t)
	ctx := context.Background()
	const admin = "00000001-0000-4000-8000-000000000001"

	for _, status := range []model.UserStatus{model.UserDeactivated, model.UserDeactivated, model.UserActive} {
		user, err := repository.SetUserStatus(ctx, admin, status)
		if err != nil || user == nil || user.Status != status || user.Username != "admin" ||
			!user.PlatformAdmin || user.PasswordHash != "" {
			t.Fatalf("SetUserStatus(%s) = %+v, %v", status, user, err)
		}
		if found, err := repository.FindUserByID(ctx, admin); err != nil || found.Status != status {
			t.Errorf("FindUserByID = %+v, %v, want %s", found, err, status)
		}
	}
	if user, err := repository.SetUserStatus(ctx, "00000001-0000-4000-8000-0000000000ff", model.UserActive); user != nil || err != nil {
		t.Errorf("unknown = %+v, %v, want nil, nil", user, err)
	}
}
