package main

import (
	"log/slog"
	"slices"
	"testing"

	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	gatewaymocks "github.com/vuhn/harness-engineering-demo/api/domain/gateway/mocks"
	"github.com/vuhn/harness-engineering-demo/api/domain/model"
	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
)

// serveUsers serves the composition root over new mocks of the stores.
func serveUsers(t *testing.T) (storeMocks, adminv1.UserServiceClient) {
	t.Helper()
	ctrl := gomock.NewController(t)
	m := storeMocks{users: gatewaymocks.NewMockUserRepository(ctrl), access: gatewaymocks.NewMockAccessChecker(ctrl)}
	srv, err := newServer(config{tokenSecret: testSecret}, stores{users: m.users, access: m.access},
		slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	return m, adminv1.NewUserServiceClient(dial(t, srv))
}

// check expects the authorizer's reads for the user u1.
func check(m storeMocks, key model.Permission, allowed bool) {
	m.users.EXPECT().FindUserByID(gomock.Any(), "u1").Return(activeUser, nil)
	m.access.EXPECT().Check(gomock.Any(), "u1", key, model.PlatformObject).Return(allowed, nil)
}

func usernames(users []*adminv1.User) []string {
	var names []string
	for _, u := range users {
		names = append(names, u.GetUsername())
	}
	return names
}

func TestListUsersEndToEnd(t *testing.T) {
	type listCase struct {
		token    string
		setup    func(m storeMocks)
		wantCode codes.Code
		want     []string
	}
	const key = model.PermissionPlatformUserList
	token := issue(t)
	none := func(storeMocks) {}
	tests := map[string]listCase{
		"a platform admin": {token: token, wantCode: codes.OK, want: []string{"ann"}, setup: func(m storeMocks) {
			check(m, key, true)
			m.users.EXPECT().ListUsers(gomock.Any(), model.ListUsersParams{Query: "an", Limit: 51}).
				Return([]model.User{{ID: "u2", Username: "ann"}}, nil)
		}},
		"no token": {wantCode: codes.Unauthenticated, setup: none},
		"refused":  {token: token, wantCode: codes.PermissionDenied, setup: func(m storeMocks) { check(m, key, false) }},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			m, client := serveUsers(t)
			tc.setup(m)

			res, err := client.ListUsers(as(t, tc.token), &adminv1.ListUsersRequest{Query: "an"})

			if status.Code(err) != tc.wantCode || !slices.Equal(usernames(res.GetUsers()), tc.want) {
				t.Errorf("ListUsers = %q, %v, want %q, %v", usernames(res.GetUsers()), err, tc.want, tc.wantCode)
			}
		})
	}
}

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

func TestGetUserEndToEnd(t *testing.T) {
	type viewCase struct {
		token    string
		setup    func(m storeMocks)
		wantCode codes.Code
		wantName string
	}
	const (
		key = model.PermissionPlatformUserView
		id  = "00000001-0000-4000-8000-000000000002"
	)
	token := issue(t)
	none := func(storeMocks) {}
	tests := map[string]viewCase{
		"a platform admin": {token: token, wantCode: codes.OK, wantName: "ann", setup: func(m storeMocks) {
			check(m, key, true)
			m.users.EXPECT().FindUserProfile(gomock.Any(), id).Return(&model.User{ID: id, Username: "ann"}, nil)
			m.users.EXPECT().ListUserMemberships(gomock.Any(), id).Return(nil, nil)
		}},
		"unknown": {token: token, wantCode: codes.NotFound, setup: func(m storeMocks) {
			check(m, key, true)
			m.users.EXPECT().FindUserProfile(gomock.Any(), id).Return(nil, nil)
		}},
		"no token": {wantCode: codes.Unauthenticated, setup: none},
		// refused before the user is looked up
		"refused": {token: token, wantCode: codes.PermissionDenied, setup: func(m storeMocks) { check(m, key, false) }},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			m, client := serveUsers(t)
			tc.setup(m)

			res, err := client.GetUser(as(t, tc.token), &adminv1.GetUserRequest{UserId: id})

			if status.Code(err) != tc.wantCode || res.GetUser().GetUsername() != tc.wantName {
				t.Errorf("GetUser = %q, %v, want %q, %v", res.GetUser().GetUsername(), err, tc.wantName, tc.wantCode)
			}
		})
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
