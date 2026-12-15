package main

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"

	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	gatewaymocks "github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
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

// The password reaches the store only as its hash, and no log record holds it.
func TestCreateUserEndToEnd(t *testing.T) {
	const password = "a secret pass phrase"
	ctrl := gomock.NewController(t)
	m := storeMocks{users: gatewaymocks.NewMockUserRepository(ctrl), access: gatewaymocks.NewMockAccessChecker(ctrl)}
	var logs bytes.Buffer
	srv, err := newServer(config{tokenSecret: testSecret}, stores{users: m.users, access: m.access},
		slog.New(slog.NewJSONHandler(&logs, nil)))
	if err != nil {
		t.Fatal(err)
	}
	check(m, model.PermissionPlatformUserCreate, true)
	var stored model.CreateUserParams
	m.users.EXPECT().CreateUser(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, params model.CreateUserParams) (*model.User, error) {
			stored = params
			return &model.User{ID: "u9", Username: params.Username, Status: model.UserActive}, nil
		})

	res, err := adminv1.NewUserServiceClient(dial(t, srv)).CreateUser(as(t, issue(t)),
		&adminv1.CreateUserRequest{Username: "ann", DisplayName: "Ann", Password: password})

	if err != nil || res.GetUser().GetId() != "u9" || !strings.HasPrefix(stored.PasswordHash, "$argon2id$") {
		t.Fatalf("CreateUser = %v, %v, stored %+v", res, err, stored)
	}
	srv.GracefulStop() // every record is written
	got := logs.String()
	if strings.Contains(got, password) || strings.Contains(got, "argon2id") ||
		!strings.Contains(got, `"msg":"activity","actor_id":"u1","action":"user.create","target_id":"u9","request_id":`) {
		t.Errorf("logs = %s", got)
	}
}

func TestEditUserEndToEnd(t *testing.T) {
	type editCase struct {
		token    string
		setup    func(m storeMocks)
		wantCode codes.Code
		wantName string
	}
	const (
		key = model.PermissionPlatformUserEdit
		id  = "00000001-0000-4000-8000-000000000002"
	)
	token := issue(t)
	none := func(storeMocks) {}
	tests := map[string]editCase{
		"a platform admin": {token: token, wantCode: codes.OK, wantName: "New", setup: func(m storeMocks) {
			check(m, key, true)
			m.users.EXPECT().RenameUser(gomock.Any(), id, "New").Return(&model.User{ID: id, DisplayName: "New"}, nil)
		}},
		"unknown": {token: token, wantCode: codes.NotFound, setup: func(m storeMocks) {
			check(m, key, true)
			m.users.EXPECT().RenameUser(gomock.Any(), id, "New").Return(nil, nil)
		}},
		"no token": {wantCode: codes.Unauthenticated, setup: none},
		"refused":  {token: token, wantCode: codes.PermissionDenied, setup: func(m storeMocks) { check(m, key, false) }},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			m, client := serveUsers(t)
			tc.setup(m)

			res, err := client.EditUser(as(t, tc.token), &adminv1.EditUserRequest{UserId: id, DisplayName: "New"})

			if status.Code(err) != tc.wantCode || res.GetUser().GetDisplayName() != tc.wantName {
				t.Errorf("EditUser = %q, %v, want %q, %v", res.GetUser().GetDisplayName(), err, tc.wantName, tc.wantCode)
			}
		})
	}
}

// With the permission check down every user RPC answers 503, and with no token
// 401; nothing is read, hashed or written.
func TestUserRPCsWithoutAVerdict(t *testing.T) {
	type deniedCase struct {
		call     func(ctx context.Context, client adminv1.UserServiceClient) error
		token    string
		setup    func(m storeMocks)
		wantCode codes.Code
	}
	const id = "00000001-0000-4000-8000-000000000002"
	token := issue(t)
	list := func(ctx context.Context, c adminv1.UserServiceClient) error {
		_, err := c.ListUsers(ctx, &adminv1.ListUsersRequest{})
		return err
	}
	view := func(ctx context.Context, c adminv1.UserServiceClient) error {
		_, err := c.GetUser(ctx, &adminv1.GetUserRequest{UserId: id})
		return err
	}
	create := func(ctx context.Context, c adminv1.UserServiceClient) error {
		_, err := c.CreateUser(ctx, &adminv1.CreateUserRequest{Username: "ann", DisplayName: "Ann", Password: "a long password"})
		return err
	}
	edit := func(ctx context.Context, c adminv1.UserServiceClient) error {
		_, err := c.EditUser(ctx, &adminv1.EditUserRequest{UserId: id, DisplayName: "Ann"})
		return err
	}
	down := func(key model.Permission) func(storeMocks) {
		return func(m storeMocks) {
			m.users.EXPECT().FindUserByID(gomock.Any(), "u1").Return(activeUser, nil)
			m.access.EXPECT().Check(gomock.Any(), "u1", key, model.PlatformObject).Return(false, errors.New("down"))
		}
	}
	none := func(storeMocks) {}
	tests := map[string]deniedCase{
		"list, check down":   {call: list, token: token, setup: down(model.PermissionPlatformUserList), wantCode: codes.Unavailable},
		"view, check down":   {call: view, token: token, setup: down(model.PermissionPlatformUserView), wantCode: codes.Unavailable},
		"create, check down": {call: create, token: token, setup: down(model.PermissionPlatformUserCreate), wantCode: codes.Unavailable},
		"edit, check down":   {call: edit, token: token, setup: down(model.PermissionPlatformUserEdit), wantCode: codes.Unavailable},
		"list, no token":     {call: list, setup: none, wantCode: codes.Unauthenticated},
		"view, no token":     {call: view, setup: none, wantCode: codes.Unauthenticated},
		"create, no token":   {call: create, setup: none, wantCode: codes.Unauthenticated},
		"edit, no token":     {call: edit, setup: none, wantCode: codes.Unauthenticated},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			m, client := serveUsers(t)
			tc.setup(m)

			err := tc.call(as(t, tc.token), client)

			if status.Code(err) != tc.wantCode {
				t.Errorf("code = %v, want %v (%v)", status.Code(err), tc.wantCode, err)
			}
		})
	}
}
