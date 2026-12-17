package mapper_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/admin/mapper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
)

func TestToUserListerInput(t *testing.T) {
	type mapCase struct {
		req  *adminv1.ListUsersRequest
		want input.UserLister
	}
	no := false
	tests := map[string]mapCase{
		"every field": {req: &adminv1.ListUsersRequest{Query: "q", PlatformAdmin: &no, PageSize: 3, PageToken: "p"},
			want: input.UserLister{Token: "tok", Query: "q", PlatformAdmin: &no, PageSize: 3, PageToken: "p"}},
		"empty": {req: &adminv1.ListUsersRequest{}, want: input.UserLister{Token: "tok"}},
		"nil":   {want: input.UserLister{Token: "tok"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got := mapper.ToUserListerInput("tok", tc.req)
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("ToUserListerInput (-want +got):\n%s", diff)
			}
		})
	}
}

func TestToListUsersResponse(t *testing.T) {
	type mapCase struct {
		out  *output.UserLister
		want *adminv1.ListUsersResponse
	}
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	tests := map[string]mapCase{
		"every field": {
			out: &output.UserLister{NextPageToken: "n", Users: []output.User{
				{ID: "u1", Username: "ann", DisplayName: "Ann", Status: "active", PlatformAdmin: true, CreatedAt: at}}},
			want: &adminv1.ListUsersResponse{NextPageToken: "n", Users: []*adminv1.User{
				{Id: "u1", Username: "ann", DisplayName: "Ann", Status: "active", PlatformAdmin: true, CreatedAt: timestamppb.New(at)}}},
		},
		"empty": {out: &output.UserLister{}, want: &adminv1.ListUsersResponse{}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToListUsersResponse(tc.out); !proto.Equal(got, tc.want) {
				t.Errorf("ToListUsersResponse = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestToUserViewerInput(t *testing.T) {
	type mapCase struct {
		req  *adminv1.GetUserRequest
		want input.UserViewer
	}
	tests := map[string]mapCase{
		"every field": {req: &adminv1.GetUserRequest{UserId: "u1"}, want: input.UserViewer{Token: "tok", UserID: "u1"}},
		"nil":         {want: input.UserViewer{Token: "tok"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToUserViewerInput("tok", tc.req); got != tc.want {
				t.Errorf("ToUserViewerInput = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestToGetUserResponse(t *testing.T) {
	type mapCase struct {
		out  *output.UserViewer
		want *adminv1.GetUserResponse
	}
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	tests := map[string]mapCase{
		"every field": {
			out: &output.UserViewer{
				User: output.User{ID: "u1", Username: "ann", DisplayName: "Ann", Status: "active", PlatformAdmin: true, CreatedAt: at},
				Memberships: []output.UserMembership{
					{TenantID: "t1", TenantName: "Acme", TenantStatus: "suspended", Role: "custom"}},
			},
			want: &adminv1.GetUserResponse{
				User: &adminv1.User{Id: "u1", Username: "ann", DisplayName: "Ann", Status: "active", PlatformAdmin: true, CreatedAt: timestamppb.New(at)},
				Memberships: []*adminv1.UserMembership{
					{TenantId: "t1", TenantName: "Acme", TenantStatus: "suspended", Role: "custom"}},
			},
		},
		"no memberships": {out: &output.UserViewer{User: output.User{ID: "u1", CreatedAt: at}},
			want: &adminv1.GetUserResponse{User: &adminv1.User{Id: "u1", CreatedAt: timestamppb.New(at)}}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToGetUserResponse(tc.out); !proto.Equal(got, tc.want) {
				t.Errorf("ToGetUserResponse = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestToUserCreatorInput(t *testing.T) {
	type mapCase struct {
		req  *adminv1.CreateUserRequest
		want input.UserCreator
	}
	tests := map[string]mapCase{
		"every field": {req: &adminv1.CreateUserRequest{Username: "ann", DisplayName: "Ann", Password: "p"},
			want: input.UserCreator{Token: "tok", Username: "ann", DisplayName: "Ann", Password: "p"}},
		"nil": {want: input.UserCreator{Token: "tok"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToUserCreatorInput("tok", tc.req); got != tc.want {
				t.Errorf("ToUserCreatorInput = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestToCreateUserResponse(t *testing.T) {
	type mapCase struct {
		out  *output.UserCreator
		want *adminv1.CreateUserResponse
	}
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	tests := map[string]mapCase{
		"every field": {
			out: &output.UserCreator{User: output.User{ID: "u1", Username: "ann", DisplayName: "Ann", Status: "active", PlatformAdmin: true, CreatedAt: at}},
			want: &adminv1.CreateUserResponse{User: &adminv1.User{Id: "u1", Username: "ann", DisplayName: "Ann", Status: "active",
				PlatformAdmin: true, CreatedAt: timestamppb.New(at)}},
		},
		"empty": {out: &output.UserCreator{User: output.User{CreatedAt: at}},
			want: &adminv1.CreateUserResponse{User: &adminv1.User{CreatedAt: timestamppb.New(at)}}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToCreateUserResponse(tc.out); !proto.Equal(got, tc.want) {
				t.Errorf("ToCreateUserResponse = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestToUserEditorInput(t *testing.T) {
	type mapCase struct {
		req  *adminv1.EditUserRequest
		want input.UserEditor
	}
	tests := map[string]mapCase{
		"every field": {req: &adminv1.EditUserRequest{UserId: "u1", DisplayName: "Ann"},
			want: input.UserEditor{Token: "tok", UserID: "u1", DisplayName: "Ann"}},
		"nil": {want: input.UserEditor{Token: "tok"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToUserEditorInput("tok", tc.req); got != tc.want {
				t.Errorf("ToUserEditorInput = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestToEditUserResponse(t *testing.T) {
	type mapCase struct {
		out  *output.UserEditor
		want *adminv1.EditUserResponse
	}
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	tests := map[string]mapCase{
		"every field": {
			out: &output.UserEditor{User: output.User{ID: "u1", Username: "ann", DisplayName: "Ann", Status: "active", PlatformAdmin: true, CreatedAt: at}},
			want: &adminv1.EditUserResponse{User: &adminv1.User{Id: "u1", Username: "ann", DisplayName: "Ann", Status: "active",
				PlatformAdmin: true, CreatedAt: timestamppb.New(at)}},
		},
		"empty": {out: &output.UserEditor{User: output.User{CreatedAt: at}},
			want: &adminv1.EditUserResponse{User: &adminv1.User{CreatedAt: timestamppb.New(at)}}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToEditUserResponse(tc.out); !proto.Equal(got, tc.want) {
				t.Errorf("ToEditUserResponse = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestToUserDeactivatorInput(t *testing.T) {
	type inputCase struct {
		req  *adminv1.DeactivateUserRequest
		want input.UserDeactivator
	}
	tests := map[string]inputCase{
		"every field, the ID in lower case": {req: &adminv1.DeactivateUserRequest{UserId: "0000000A"},
			want: input.UserDeactivator{Token: "tok", UserID: "0000000a"}},
		"no request": {want: input.UserDeactivator{Token: "tok"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToUserDeactivatorInput("tok", tc.req); got != tc.want {
				t.Errorf("input = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestToDeactivateUserResponse(t *testing.T) {
	type responseCase struct {
		out  output.UserDeactivator
		want *adminv1.DeactivateUserResponse
	}
	at := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	tests := map[string]responseCase{
		"every field": {
			out: output.UserDeactivator{User: output.User{ID: "u1", Username: "ann", DisplayName: "Ann",
				Status: "deactivated", PlatformAdmin: true, CreatedAt: at}},
			want: &adminv1.DeactivateUserResponse{User: &adminv1.User{Id: "u1", Username: "ann", DisplayName: "Ann",
				Status: "deactivated", PlatformAdmin: true, CreatedAt: timestamppb.New(at)}},
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToDeactivateUserResponse(&tc.out); !proto.Equal(got, tc.want) {
				t.Errorf("response = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestToUserReactivatorInput(t *testing.T) {
	type inputCase struct {
		req  *adminv1.ReactivateUserRequest
		want input.UserReactivator
	}
	tests := map[string]inputCase{
		"every field, the ID in lower case": {req: &adminv1.ReactivateUserRequest{UserId: "0000000A"},
			want: input.UserReactivator{Token: "tok", UserID: "0000000a"}},
		"no request": {want: input.UserReactivator{Token: "tok"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToUserReactivatorInput("tok", tc.req); got != tc.want {
				t.Errorf("input = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestToReactivateUserResponse(t *testing.T) {
	type responseCase struct {
		out  output.UserReactivator
		want *adminv1.ReactivateUserResponse
	}
	at := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	tests := map[string]responseCase{
		"every field": {
			out: output.UserReactivator{User: output.User{ID: "u1", Username: "ann", DisplayName: "Ann",
				Status: "active", PlatformAdmin: true, CreatedAt: at}},
			want: &adminv1.ReactivateUserResponse{User: &adminv1.User{Id: "u1", Username: "ann", DisplayName: "Ann",
				Status: "active", PlatformAdmin: true, CreatedAt: timestamppb.New(at)}},
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToReactivateUserResponse(&tc.out); !proto.Equal(got, tc.want) {
				t.Errorf("response = %v, want %v", got, tc.want)
			}
		})
	}
}
