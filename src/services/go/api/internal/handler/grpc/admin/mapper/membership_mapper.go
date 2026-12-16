package mapper

import (
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
)

func toMember(m output.Member) *adminv1.Member {
	return &adminv1.Member{
		UserId:      m.UserID,
		Username:    m.Username,
		DisplayName: m.DisplayName,
		UserStatus:  m.UserStatus,
		Role:        m.Role,
	}
}

// ToMemberListerInput maps the request and the caller's token to the usecase input.
func ToMemberListerInput(token string, req *adminv1.ListTenantMembersRequest) input.MemberLister {
	return input.MemberLister{Token: token, TenantID: canonicalID(req.GetTenantId()), PageSize: int(req.GetPageSize()), PageToken: req.GetPageToken()}
}

// ToListTenantMembersResponse maps the usecase output to the response.
func ToListTenantMembersResponse(out *output.MemberLister) *adminv1.ListTenantMembersResponse {
	res := &adminv1.ListTenantMembersResponse{NextPageToken: out.NextPageToken}
	for _, m := range out.Members {
		res.Members = append(res.Members, toMember(m))
	}
	return res
}

// ToMemberAdderInput maps the request and the caller's token to the usecase input.
func ToMemberAdderInput(token string, req *adminv1.AddMemberRequest) input.MemberAdder {
	return input.MemberAdder{Token: token, TenantID: canonicalID(req.GetTenantId()), UserID: canonicalID(req.GetUserId()), Role: req.GetRole()}
}

// ToAddMemberResponse maps the usecase output to the response.
func ToAddMemberResponse(out *output.MemberAdder) *adminv1.AddMemberResponse {
	return &adminv1.AddMemberResponse{Member: toMember(out.Member)}
}

// ToMemberRoleChangerInput maps the request and the caller's token to the usecase input.
func ToMemberRoleChangerInput(token string, req *adminv1.ChangeMemberRoleRequest) input.MemberRoleChanger {
	return input.MemberRoleChanger{Token: token, TenantID: canonicalID(req.GetTenantId()), UserID: canonicalID(req.GetUserId()), Role: req.GetRole()}
}

// ToChangeMemberRoleResponse maps the usecase output to the response.
func ToChangeMemberRoleResponse(out *output.MemberRoleChanger) *adminv1.ChangeMemberRoleResponse {
	return &adminv1.ChangeMemberRoleResponse{Member: toMember(out.Member)}
}

// ToMemberRemoverInput maps the request and the caller's token to the usecase input.
func ToMemberRemoverInput(token string, req *adminv1.RemoveMemberRequest) input.MemberRemover {
	return input.MemberRemover{Token: token, TenantID: canonicalID(req.GetTenantId()), UserID: canonicalID(req.GetUserId())}
}
