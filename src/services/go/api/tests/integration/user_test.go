package integration

import (
	"maps"
	"slices"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

func TestIntegrationListUsers(t *testing.T) {
	api := startAdminAPI(t)
	users := adminv1.NewUserServiceClient(api.conn)

	res, err := users.ListUsers(as(t, api.admin), &adminv1.ListUsersRequest{PageSize: 2})
	if err != nil {
		t.Fatal(err)
	}
	next, err := users.ListUsers(as(t, api.admin), &adminv1.ListUsersRequest{PageSize: 2, PageToken: res.GetNextPageToken()})
	if err != nil {
		t.Fatal(err)
	}
	got := append(usernames(res.GetUsers()), usernames(next.GetUsers())...)
	if want := []string{"admin", "alice", "bob", "carol"}; !slices.Equal(got, want) || !res.GetUsers()[0].GetPlatformAdmin() {
		t.Errorf("users = %q, want %q with admin a platform admin", got, want)
	}

	admins := true
	res, err = users.ListUsers(as(t, api.admin), &adminv1.ListUsersRequest{Query: "a", PlatformAdmin: &admins})
	if err != nil || !slices.Equal(usernames(res.GetUsers()), []string{"admin"}) {
		t.Errorf("admins = %q, %v", usernames(res.GetUsers()), err)
	}

	for _, token := range []string{api.tenant, api.member} {
		if _, err := users.ListUsers(as(t, token), &adminv1.ListUsersRequest{}); status.Code(err) != codes.PermissionDenied {
			t.Errorf("a tenant user got %v, want PermissionDenied", err)
		}
	}
}

func TestIntegrationGetUser(t *testing.T) {
	api := startAdminAPI(t)
	users := adminv1.NewUserServiceClient(api.conn)
	const alice = "00000001-0000-4000-8000-000000000002"
	if _, err := api.db.Exec("UPDATE tenants SET status = 'deleted', deleted_at = now() WHERE name = 'Globex'"); err != nil {
		t.Fatal(err)
	}

	res, err := users.GetUser(as(t, api.admin), &adminv1.GetUserRequest{UserId: alice})

	if err != nil || res.GetUser().GetUsername() != "alice" || len(res.GetMemberships()) != 1 ||
		res.GetMemberships()[0].GetTenantName() != "Acme" {
		t.Errorf("GetUser = %v, %v, want alice in Acme only", res, err)
	}
	for _, token := range []string{api.tenant, api.member} {
		for _, id := range []string{alice, "00000001-0000-4000-8000-0000000000ff"} {
			if _, err := users.GetUser(as(t, token), &adminv1.GetUserRequest{UserId: id}); status.Code(err) != codes.PermissionDenied {
				t.Errorf("a tenant user got %v for %s, want PermissionDenied", err, id)
			}
		}
	}
}

// One of the callers creates the user; every other is told the name is taken.
func TestIntegrationCreateUserConcurrent(t *testing.T) {
	api := startAdminAPI(t)
	users := adminv1.NewUserServiceClient(api.conn)
	names := []string{"nora", "Nora", "NORA", "noRa", "norA", "nORA"}
	ctx := as(t, api.admin)

	answers := make(chan codes.Code, len(names))
	start := make(chan struct{})
	for _, name := range names {
		go func() {
			<-start
			_, err := users.CreateUser(ctx, &adminv1.CreateUserRequest{Username: name, DisplayName: "Nora", Password: "a long password"})
			answers <- status.Code(err)
		}()
	}
	close(start)
	got := map[codes.Code]int{}
	for range names {
		got[<-answers]++
	}

	if want := map[codes.Code]int{codes.OK: 1, codes.AlreadyExists: len(names) - 1}; !maps.Equal(got, want) {
		t.Errorf("answers = %v, want %v", got, want)
	}
	var rows int
	if err := api.db.QueryRow("SELECT count(*) FROM users WHERE lower(username) = 'nora'").Scan(&rows); err != nil || rows != 1 {
		t.Errorf("rows = %d, %v, want 1", rows, err)
	}
}

func TestIntegrationCreateUser(t *testing.T) {
	api := startAdminAPI(t)
	users := adminv1.NewUserServiceClient(api.conn)
	auth := apiv1.NewAuthServiceClient(api.conn)
	req := &adminv1.CreateUserRequest{Username: "nora", DisplayName: "Nora", Password: "a long password"}
	for _, token := range []string{api.tenant, api.member} {
		if _, err := users.CreateUser(as(t, token), req); status.Code(err) != codes.PermissionDenied {
			t.Errorf("a tenant user got %v, want PermissionDenied", err)
		}
	}

	res, err := users.CreateUser(as(t, api.admin), req)

	if err != nil || res.GetUser().GetStatus() != "active" || res.GetUser().GetPlatformAdmin() {
		t.Fatalf("CreateUser = %v, %v", res, err)
	}
	found, err := users.ListUsers(as(t, api.admin), &adminv1.ListUsersRequest{Query: "NOR"})
	if err != nil || !slices.Equal(usernames(found.GetUsers()), []string{"nora"}) {
		t.Errorf("search = %q, %v", usernames(found.GetUsers()), err)
	}
	if _, err := auth.SignIn(as(t, ""), &apiv1.SignInRequest{Username: "nora", Password: req.Password}); err != nil {
		t.Errorf("the new user cannot sign in: %v", err)
	}
}

func TestIntegrationEditUser(t *testing.T) {
	api := startAdminAPI(t)
	users := adminv1.NewUserServiceClient(api.conn)
	const alice = "00000001-0000-4000-8000-000000000002"
	for _, token := range []string{api.tenant, api.member} {
		for _, id := range []string{alice, "00000001-0000-4000-8000-0000000000ff"} {
			_, err := users.EditUser(as(t, token), &adminv1.EditUserRequest{UserId: id, DisplayName: "Mallory"})
			if status.Code(err) != codes.PermissionDenied {
				t.Errorf("a tenant user got %v for %s, want PermissionDenied", err, id)
			}
		}
	}

	res, err := users.EditUser(as(t, api.admin), &adminv1.EditUserRequest{UserId: alice, DisplayName: "Alice A"})

	if err != nil || res.GetUser().GetDisplayName() != "Alice A" || res.GetUser().GetUsername() != "alice" {
		t.Errorf("EditUser = %v, %v", res, err)
	}
	var name string
	if err := api.db.QueryRow("SELECT display_name FROM users WHERE id = $1", alice).Scan(&name); err != nil || name != "Alice A" {
		t.Errorf("display_name = %q, %v", name, err)
	}
}
