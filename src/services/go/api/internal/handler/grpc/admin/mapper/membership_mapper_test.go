package mapper_test

import (
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/admin/mapper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
)

var (
	member   = output.Member{UserID: "u1", Username: "ann", DisplayName: "Ann", UserStatus: "active", Role: "custom"}
	protoAnn = &adminv1.Member{UserId: "u1", Username: "ann", DisplayName: "Ann", UserStatus: "active", Role: "custom"}
)

func TestToMemberAdderInput(t *testing.T) {
	type inputCase struct {
		token string
		req   *adminv1.AddMemberRequest
		want  input.MemberAdder
	}
	tests := map[string]inputCase{
		"every field": {token: "tok", req: &adminv1.AddMemberRequest{TenantId: "t1", UserId: "u1", Role: "member"},
			want: input.MemberAdder{Token: "tok", TenantID: "t1", UserID: "u1", Role: "member"}},
		"nil request": {},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToMemberAdderInput(tc.token, tc.req); got != tc.want {
				t.Errorf("input = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestToMemberRoleChangerInput(t *testing.T) {
	type inputCase struct {
		token string
		req   *adminv1.ChangeMemberRoleRequest
		want  input.MemberRoleChanger
	}
	tests := map[string]inputCase{
		"every field": {token: "tok", req: &adminv1.ChangeMemberRoleRequest{TenantId: "t1", UserId: "u1", Role: "member"},
			want: input.MemberRoleChanger{Token: "tok", TenantID: "t1", UserID: "u1", Role: "member"}},
		"nil request": {},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToMemberRoleChangerInput(tc.token, tc.req); got != tc.want {
				t.Errorf("input = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestToMemberRemoverInput(t *testing.T) {
	type inputCase struct {
		token string
		req   *adminv1.RemoveMemberRequest
		want  input.MemberRemover
	}
	tests := map[string]inputCase{
		"every field": {token: "tok", req: &adminv1.RemoveMemberRequest{TenantId: "t1", UserId: "u1"},
			want: input.MemberRemover{Token: "tok", TenantID: "t1", UserID: "u1"}},
		"nil request": {},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToMemberRemoverInput(tc.token, tc.req); got != tc.want {
				t.Errorf("input = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestToMemberListerInput(t *testing.T) {
	type inputCase struct {
		token string
		req   *adminv1.ListTenantMembersRequest
		want  input.MemberLister
	}
	tests := map[string]inputCase{
		"every field": {token: "tok", req: &adminv1.ListTenantMembersRequest{TenantId: "t1", PageSize: 3, PageToken: "p"},
			want: input.MemberLister{Token: "tok", TenantID: "t1", PageSize: 3, PageToken: "p"}},
		"nil request": {},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToMemberListerInput(tc.token, tc.req); got != tc.want {
				t.Errorf("input = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestToListTenantMembersResponse(t *testing.T) {
	type responseCase struct {
		out  *output.MemberLister
		want *adminv1.ListTenantMembersResponse
	}
	tests := map[string]responseCase{
		"every field": {out: &output.MemberLister{Members: []output.Member{member}, NextPageToken: "n"},
			want: &adminv1.ListTenantMembersResponse{Members: []*adminv1.Member{protoAnn}, NextPageToken: "n"}},
		"empty": {out: &output.MemberLister{}, want: &adminv1.ListTenantMembersResponse{}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToListTenantMembersResponse(tc.out); !proto.Equal(got, tc.want) {
				t.Errorf("response = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestToAddMemberResponse(t *testing.T) {
	type responseCase struct {
		out  *output.MemberAdder
		want *adminv1.AddMemberResponse
	}
	tests := map[string]responseCase{
		"every field": {out: &output.MemberAdder{Member: member}, want: &adminv1.AddMemberResponse{Member: protoAnn}},
		"empty":       {out: &output.MemberAdder{}, want: &adminv1.AddMemberResponse{Member: &adminv1.Member{}}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToAddMemberResponse(tc.out); !proto.Equal(got, tc.want) {
				t.Errorf("response = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestToChangeMemberRoleResponse(t *testing.T) {
	type responseCase struct {
		out  *output.MemberRoleChanger
		want *adminv1.ChangeMemberRoleResponse
	}
	tests := map[string]responseCase{
		"every field": {out: &output.MemberRoleChanger{Member: member}, want: &adminv1.ChangeMemberRoleResponse{Member: protoAnn}},
		"empty":       {out: &output.MemberRoleChanger{}, want: &adminv1.ChangeMemberRoleResponse{Member: &adminv1.Member{}}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToChangeMemberRoleResponse(tc.out); !proto.Equal(got, tc.want) {
				t.Errorf("response = %v, want %v", got, tc.want)
			}
		})
	}
}
