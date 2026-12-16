package integration

import (
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/testing/protocmp"

	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
)

func TestIntegrationListUsers(t *testing.T) {
	type listUsersCase struct {
		caller   string // "admin", "tenant" or "member"
		file     string // case file with the request and the response
		wantCode codes.Code
		wantMsg  string // the message of the error, empty when the call succeeds
	}
	tests := map[string]listUsersCase{
		"every user":      {caller: "admin", file: "list_users_all", wantCode: codes.OK},
		"the first page":  {caller: "admin", file: "list_users_page1", wantCode: codes.OK},
		"the second page": {caller: "admin", file: "list_users_page2", wantCode: codes.OK},
		"the last page":   {caller: "admin", file: "list_users_page3", wantCode: codes.OK},
		"a platform admin filters platform admins": {caller: "admin", file: "list_users_platform_admins", wantCode: codes.OK},
		"a tenant admin is denied":                 {caller: "tenant", file: "list_users_denied", wantCode: codes.PermissionDenied, wantMsg: "permission denied"},
		"a member is denied":                       {caller: "member", file: "list_users_denied", wantCode: codes.PermissionDenied, wantMsg: "permission denied"},
	}
	api := startAdminAPI(t)
	users := adminv1.NewUserServiceClient(api.conn)

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var req adminv1.ListUsersRequest
			var want adminv1.ListUsersResponse
			readCase(t, tc.file, &req, &want)

			got, err := users.ListUsers(as(t, api.tokens[tc.caller]), &req)

			if got := status.Convert(err); got.Code() != tc.wantCode || got.Message() != tc.wantMsg {
				t.Errorf("error = %v %q, want %v %q", got.Code(), got.Message(), tc.wantCode, tc.wantMsg)
			}
			if diff := diffProto(&want, got); diff != "" {
				t.Errorf("response (-want +got):\n%s", diff)
			}
		})
	}
}

func TestIntegrationGetUser(t *testing.T) {
	type getUserCase struct {
		caller   string // "admin", "tenant" or "member"
		file     string // case file with the request and the response
		wantCode codes.Code
		wantMsg  string // the message of the error, empty when the call succeeds
	}
	tests := map[string]getUserCase{
		"a platform admin":                    {caller: "admin", file: "get_user", wantCode: codes.OK},
		"a tenant admin is denied":            {caller: "tenant", file: "get_user_denied", wantCode: codes.PermissionDenied, wantMsg: "permission denied"},
		"a member is denied":                  {caller: "member", file: "get_user_denied", wantCode: codes.PermissionDenied, wantMsg: "permission denied"},
		"a tenant admin is denied on unknown": {caller: "tenant", file: "get_user_unknown", wantCode: codes.PermissionDenied, wantMsg: "permission denied"},
		"a member is denied on unknown":       {caller: "member", file: "get_user_unknown", wantCode: codes.PermissionDenied, wantMsg: "permission denied"},
	}
	api := startAdminAPI(t, "deleted-globex")
	users := adminv1.NewUserServiceClient(api.conn)

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var req adminv1.GetUserRequest
			var want adminv1.GetUserResponse
			readCase(t, tc.file, &req, &want)

			got, err := users.GetUser(as(t, api.tokens[tc.caller]), &req)

			if got := status.Convert(err); got.Code() != tc.wantCode || got.Message() != tc.wantMsg {
				t.Errorf("error = %v %q, want %v %q", got.Code(), got.Message(), tc.wantCode, tc.wantMsg)
			}
			if diff := diffProto(&want, got); diff != "" {
				t.Errorf("response (-want +got):\n%s", diff)
			}
		})
	}
}

// One of the callers creates the user; every other is told the name is taken.
func TestIntegrationCreateUserConcurrent(t *testing.T) {
	type concurrentCase struct {
		file      string // case file: the request and the response of the caller that wins
		usernames []string
		wantMsg   string // what every other caller is told
	}
	tests := map[string]concurrentCase{
		"the same name in different cases": {
			file:      "create_user_concurrent",
			usernames: []string{"nora", "Nora", "NORA", "noRa", "norA", "nORA"},
			wantMsg:   "username is already taken",
		},
	}
	api := startAdminAPI(t)
	users := adminv1.NewUserServiceClient(api.conn)

	type answer struct {
		username string
		response *adminv1.CreateUserResponse
		err      error
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var req adminv1.CreateUserRequest
			var want adminv1.CreateUserResponse
			readCase(t, tc.file, &req, &want)
			ctx := as(t, api.tokens["admin"])
			answers := make(chan answer, len(tc.usernames))
			start := make(chan struct{})
			for _, username := range tc.usernames {
				go func() {
					<-start
					r := proto.Clone(&req).(*adminv1.CreateUserRequest)
					r.Username = username
					got, err := users.CreateUser(ctx, r)
					answers <- answer{username: username, response: got, err: err}
				}()
			}
			close(start)
			var created, refused int
			for range tc.usernames {
				a := <-answers
				if a.err != nil {
					// a refused caller is told the name is taken and gets no data
					if e := status.Convert(a.err); e.Code() != codes.AlreadyExists || e.Message() != tc.wantMsg {
						t.Errorf("%s: error = %v %q, want %v %q", a.username, e.Code(), e.Message(), codes.AlreadyExists, tc.wantMsg)
					}
					refused++
					continue
				}
				// the winner gets the user it asked for; the server makes the id and the creation time
				wantUser := proto.Clone(&want).(*adminv1.CreateUserResponse)
				wantUser.User.Username = a.username
				if diff := diffProto(wantUser, a.response, protocmp.IgnoreFields(&adminv1.User{}, "id", "created_at")); diff != "" {
					t.Errorf("%s: response (-want +got):\n%s", a.username, diff)
				}
				created++
			}
			if created != 1 || refused != len(tc.usernames)-1 {
				t.Errorf("created %d, refused %d, want 1 and %d", created, refused, len(tc.usernames)-1)
			}
		})
	}
}

func TestIntegrationCreateUser(t *testing.T) {
	type createUserCase struct {
		caller   string // "admin", "tenant" or "member"
		file     string // case file with the request and the response
		wantCode codes.Code
		wantMsg  string // the message of the error, empty when the call succeeds
	}
	tests := map[string]createUserCase{
		"a platform admin":         {caller: "admin", file: "create_user", wantCode: codes.OK},
		"a tenant admin is denied": {caller: "tenant", file: "create_user_denied", wantCode: codes.PermissionDenied, wantMsg: "permission denied"},
		"a member is denied":       {caller: "member", file: "create_user_denied", wantCode: codes.PermissionDenied, wantMsg: "permission denied"},
	}
	api := startAdminAPI(t)
	users := adminv1.NewUserServiceClient(api.conn)

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var req adminv1.CreateUserRequest
			var want adminv1.CreateUserResponse
			readCase(t, tc.file, &req, &want)

			got, err := users.CreateUser(as(t, api.tokens[tc.caller]), &req)

			if got := status.Convert(err); got.Code() != tc.wantCode || got.Message() != tc.wantMsg {
				t.Errorf("error = %v %q, want %v %q", got.Code(), got.Message(), tc.wantCode, tc.wantMsg)
			}
			// the server makes the id and the creation time
			if diff := diffProto(&want, got, protocmp.IgnoreFields(&adminv1.User{}, "id", "created_at")); diff != "" {
				t.Errorf("response (-want +got):\n%s", diff)
			}
		})
	}
}

func TestIntegrationEditUser(t *testing.T) {
	type editUserCase struct {
		caller   string // "admin", "tenant" or "member"
		file     string // case file with the request and the response
		wantCode codes.Code
		wantMsg  string // the message of the error, empty when the call succeeds
	}
	tests := map[string]editUserCase{
		"a platform admin":                    {caller: "admin", file: "edit_user", wantCode: codes.OK},
		"a tenant admin is denied":            {caller: "tenant", file: "edit_user_denied", wantCode: codes.PermissionDenied, wantMsg: "permission denied"},
		"a member is denied":                  {caller: "member", file: "edit_user_denied", wantCode: codes.PermissionDenied, wantMsg: "permission denied"},
		"a tenant admin is denied on unknown": {caller: "tenant", file: "edit_user_unknown", wantCode: codes.PermissionDenied, wantMsg: "permission denied"},
		"a member is denied on unknown":       {caller: "member", file: "edit_user_unknown", wantCode: codes.PermissionDenied, wantMsg: "permission denied"},
	}
	api := startAdminAPI(t)
	users := adminv1.NewUserServiceClient(api.conn)

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var req adminv1.EditUserRequest
			var want adminv1.EditUserResponse
			readCase(t, tc.file, &req, &want)

			got, err := users.EditUser(as(t, api.tokens[tc.caller]), &req)

			if got := status.Convert(err); got.Code() != tc.wantCode || got.Message() != tc.wantMsg {
				t.Errorf("error = %v %q, want %v %q", got.Code(), got.Message(), tc.wantCode, tc.wantMsg)
			}
			if diff := diffProto(&want, got); diff != "" {
				t.Errorf("response (-want +got):\n%s", diff)
			}
		})
	}
}
