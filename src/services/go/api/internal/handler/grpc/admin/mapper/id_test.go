package mapper_test

import (
	"testing"

	"github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/admin/mapper"
	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
)

// Every ID that may end up in a tuple or a lookup leaves the mappers in lower case.
func TestMappersLowerCaseIDs(t *testing.T) {
	const upper, lower = "0000000A-ABCD-4000-8000-00000000000F", "0000000a-abcd-4000-8000-00000000000f"
	type idCase struct{ got string }
	adder := mapper.ToMemberAdderInput("t", &adminv1.AddMemberRequest{TenantId: upper, UserId: upper})
	changer := mapper.ToMemberRoleChangerInput("t", &adminv1.ChangeMemberRoleRequest{TenantId: upper, UserId: upper})
	remover := mapper.ToMemberRemoverInput("t", &adminv1.RemoveMemberRequest{TenantId: upper, UserId: upper})
	tests := map[string]idCase{
		"add, tenant":    {adder.TenantID},
		"add, user":      {adder.UserID},
		"change, tenant": {changer.TenantID},
		"change, user":   {changer.UserID},
		"remove, tenant": {remover.TenantID},
		"remove, user":   {remover.UserID},
		"list members":   {mapper.ToMemberListerInput("t", &adminv1.ListTenantMembersRequest{TenantId: upper}).TenantID},
		"create, admin":  {mapper.ToTenantCreatorInput("t", &adminv1.CreateTenantRequest{AdminUserId: upper}).AdminUserID},
		"view":           {mapper.ToTenantViewerInput("t", &adminv1.GetTenantRequest{TenantId: upper}).TenantID},
		"rename":         {mapper.ToTenantRenamerInput("t", &adminv1.RenameTenantRequest{TenantId: upper}).TenantID},
		"assistant":      {mapper.ToTenantAssistantSetterInput("t", &adminv1.SetTenantAssistantRequest{TenantId: upper}).TenantID},
		"suspend":        {mapper.ToTenantSuspenderInput("t", &adminv1.SuspendTenantRequest{TenantId: upper}).TenantID},
		"reactivate":     {mapper.ToTenantReactivatorInput("t", &adminv1.ReactivateTenantRequest{TenantId: upper}).TenantID},
		"delete":         {mapper.ToTenantDeleterInput("t", &adminv1.DeleteTenantRequest{TenantId: upper}).TenantID},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if tc.got != lower {
				t.Errorf("id = %q, want %q", tc.got, lower)
			}
		})
	}
}
