package mapper_test

import (
	"testing"
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/admin/mapper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
)

func TestToTenantListerInput(t *testing.T) {
	type inputCase struct {
		token string
		req   *adminv1.ListTenantsRequest
		want  input.TenantLister
	}
	tests := map[string]inputCase{
		"every field": {token: "t", req: &adminv1.ListTenantsRequest{Status: "active", PageSize: 7, PageToken: "p"},
			want: input.TenantLister{Token: "t", Status: "active", PageSize: 7, PageToken: "p"}},
		"nil request": {},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToTenantListerInput(tc.token, tc.req); got != tc.want {
				t.Errorf("input = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestToListTenantsResponse(t *testing.T) {
	type responseCase struct {
		out  *output.TenantLister
		want *adminv1.ListTenantsResponse
	}
	created := time.Unix(1_800_000_000, 0)
	tests := map[string]responseCase{
		"every field": {
			out: &output.TenantLister{NextPageToken: "n", Tenants: []output.Tenant{
				{ID: "t1", Name: "Acme", Status: "active", TenantAdminCount: 1, MemberCount: 5, CreatedAt: created}}},
			want: &adminv1.ListTenantsResponse{NextPageToken: "n", Tenants: []*adminv1.Tenant{
				{Id: "t1", Name: "Acme", Status: "active", TenantAdminCount: 1, MemberCount: 5, CreatedAt: timestamppb.New(created)}}},
		},
		"empty": {out: &output.TenantLister{}, want: &adminv1.ListTenantsResponse{}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToListTenantsResponse(tc.out); !proto.Equal(got, tc.want) {
				t.Errorf("response = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestToTenantViewerInput(t *testing.T) {
	type inputCase struct {
		token string
		req   *adminv1.GetTenantRequest
		want  input.TenantViewer
	}
	tests := map[string]inputCase{
		"every field": {token: "t", req: &adminv1.GetTenantRequest{TenantId: "i"}, want: input.TenantViewer{Token: "t", TenantID: "i"}},
		"nil request": {},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToTenantViewerInput(tc.token, tc.req); got != tc.want {
				t.Errorf("input = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestToGetTenantResponse(t *testing.T) {
	type responseCase struct {
		out  *output.TenantViewer
		want *adminv1.GetTenantResponse
	}
	created := time.Unix(1_800_000_000, 0)
	tests := map[string]responseCase{
		"every field": {
			out: &output.TenantViewer{AssistantEnabled: true, Tenant: output.Tenant{
				ID: "t1", Name: "Acme", Status: "active", TenantAdminCount: 1, MemberCount: 5, CreatedAt: created}},
			want: &adminv1.GetTenantResponse{AssistantEnabled: true, Tenant: &adminv1.Tenant{
				Id: "t1", Name: "Acme", Status: "active", TenantAdminCount: 1, MemberCount: 5, CreatedAt: timestamppb.New(created)}},
		},
		"empty": {out: &output.TenantViewer{}, want: &adminv1.GetTenantResponse{Tenant: &adminv1.Tenant{CreatedAt: timestamppb.New(time.Time{})}}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToGetTenantResponse(tc.out); !proto.Equal(got, tc.want) {
				t.Errorf("response = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestToTenantCreatorInput(t *testing.T) {
	type inputCase struct {
		token string
		req   *adminv1.CreateTenantRequest
		want  input.TenantCreator
	}
	tests := map[string]inputCase{
		"every field": {token: "tok", req: &adminv1.CreateTenantRequest{Name: "New", AdminUserId: "u9"},
			want: input.TenantCreator{Token: "tok", Name: "New", AdminUserID: "u9"}},
		"nil request": {},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToTenantCreatorInput(tc.token, tc.req); got != tc.want {
				t.Errorf("input = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestToCreateTenantResponse(t *testing.T) {
	type responseCase struct {
		out  *output.TenantCreator
		want *adminv1.CreateTenantResponse
	}
	created := time.Unix(1_800_000_000, 0)
	tests := map[string]responseCase{
		"every field": {
			out: &output.TenantCreator{Tenant: output.Tenant{
				ID: "t1", Name: "Acme", Status: "active", TenantAdminCount: 1, MemberCount: 5, CreatedAt: created}},
			want: &adminv1.CreateTenantResponse{Tenant: &adminv1.Tenant{
				Id: "t1", Name: "Acme", Status: "active", TenantAdminCount: 1, MemberCount: 5, CreatedAt: timestamppb.New(created)}},
		},
		"empty": {out: &output.TenantCreator{}, want: &adminv1.CreateTenantResponse{Tenant: &adminv1.Tenant{CreatedAt: timestamppb.New(time.Time{})}}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToCreateTenantResponse(tc.out); !proto.Equal(got, tc.want) {
				t.Errorf("response = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestToTenantRenamerInput(t *testing.T) {
	type inputCase struct {
		token string
		req   *adminv1.RenameTenantRequest
		want  input.TenantRenamer
	}
	tests := map[string]inputCase{
		"every field": {token: "tok", req: &adminv1.RenameTenantRequest{TenantId: "t1", Name: "New"},
			want: input.TenantRenamer{Token: "tok", TenantID: "t1", Name: "New"}},
		"nil request": {},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToTenantRenamerInput(tc.token, tc.req); got != tc.want {
				t.Errorf("input = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestToRenameTenantResponse(t *testing.T) {
	type responseCase struct {
		out  *output.TenantRenamer
		want *adminv1.RenameTenantResponse
	}
	created := time.Unix(1_800_000_000, 0)
	tests := map[string]responseCase{
		"every field": {
			out: &output.TenantRenamer{Tenant: output.Tenant{
				ID: "t1", Name: "Acme", Status: "active", TenantAdminCount: 1, MemberCount: 5, CreatedAt: created}},
			want: &adminv1.RenameTenantResponse{Tenant: &adminv1.Tenant{
				Id: "t1", Name: "Acme", Status: "active", TenantAdminCount: 1, MemberCount: 5, CreatedAt: timestamppb.New(created)}},
		},
		"empty": {out: &output.TenantRenamer{}, want: &adminv1.RenameTenantResponse{Tenant: &adminv1.Tenant{CreatedAt: timestamppb.New(time.Time{})}}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToRenameTenantResponse(tc.out); !proto.Equal(got, tc.want) {
				t.Errorf("response = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestToTenantAssistantSetterInput(t *testing.T) {
	type inputCase struct {
		token string
		req   *adminv1.SetTenantAssistantRequest
		want  input.TenantAssistantSetter
	}
	tests := map[string]inputCase{
		"every field": {token: "tok", req: &adminv1.SetTenantAssistantRequest{TenantId: "t1", Enabled: true},
			want: input.TenantAssistantSetter{Token: "tok", TenantID: "t1", Enabled: true}},
		"nil request": {},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToTenantAssistantSetterInput(tc.token, tc.req); got != tc.want {
				t.Errorf("input = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestToSetTenantAssistantResponse(t *testing.T) {
	type responseCase struct {
		out  *output.TenantAssistantSetter
		want *adminv1.SetTenantAssistantResponse
	}
	created := time.Unix(1_800_000_000, 0)
	tests := map[string]responseCase{
		"every field": {
			out: &output.TenantAssistantSetter{Tenant: output.Tenant{
				ID: "t1", Name: "Acme", Status: "active", TenantAdminCount: 1, MemberCount: 5, CreatedAt: created}},
			want: &adminv1.SetTenantAssistantResponse{Tenant: &adminv1.Tenant{
				Id: "t1", Name: "Acme", Status: "active", TenantAdminCount: 1, MemberCount: 5, CreatedAt: timestamppb.New(created)}},
		},
		"empty": {out: &output.TenantAssistantSetter{}, want: &adminv1.SetTenantAssistantResponse{Tenant: &adminv1.Tenant{CreatedAt: timestamppb.New(time.Time{})}}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToSetTenantAssistantResponse(tc.out); !proto.Equal(got, tc.want) {
				t.Errorf("response = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestToTenantSuspenderInput(t *testing.T) {
	type inputCase struct {
		token string
		req   *adminv1.SuspendTenantRequest
		want  input.TenantSuspender
	}
	tests := map[string]inputCase{
		"every field": {token: "tok", req: &adminv1.SuspendTenantRequest{TenantId: "t1"},
			want: input.TenantSuspender{Token: "tok", TenantID: "t1"}},
		"nil request": {},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToTenantSuspenderInput(tc.token, tc.req); got != tc.want {
				t.Errorf("input = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestToSuspendTenantResponse(t *testing.T) {
	type responseCase struct {
		out  *output.TenantSuspender
		want *adminv1.SuspendTenantResponse
	}
	created := time.Unix(1_800_000_000, 0)
	tests := map[string]responseCase{
		"every field": {
			out: &output.TenantSuspender{Tenant: output.Tenant{
				ID: "t1", Name: "Acme", Status: "active", TenantAdminCount: 1, MemberCount: 5, CreatedAt: created}},
			want: &adminv1.SuspendTenantResponse{Tenant: &adminv1.Tenant{
				Id: "t1", Name: "Acme", Status: "active", TenantAdminCount: 1, MemberCount: 5, CreatedAt: timestamppb.New(created)}},
		},
		"empty": {out: &output.TenantSuspender{}, want: &adminv1.SuspendTenantResponse{Tenant: &adminv1.Tenant{CreatedAt: timestamppb.New(time.Time{})}}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToSuspendTenantResponse(tc.out); !proto.Equal(got, tc.want) {
				t.Errorf("response = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestToTenantReactivatorInput(t *testing.T) {
	type inputCase struct {
		token string
		req   *adminv1.ReactivateTenantRequest
		want  input.TenantReactivator
	}
	tests := map[string]inputCase{
		"every field": {token: "tok", req: &adminv1.ReactivateTenantRequest{TenantId: "t1"},
			want: input.TenantReactivator{Token: "tok", TenantID: "t1"}},
		"nil request": {},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToTenantReactivatorInput(tc.token, tc.req); got != tc.want {
				t.Errorf("input = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestToReactivateTenantResponse(t *testing.T) {
	type responseCase struct {
		out  *output.TenantReactivator
		want *adminv1.ReactivateTenantResponse
	}
	created := time.Unix(1_800_000_000, 0)
	tests := map[string]responseCase{
		"every field": {
			out: &output.TenantReactivator{Tenant: output.Tenant{
				ID: "t1", Name: "Acme", Status: "active", TenantAdminCount: 1, MemberCount: 5, CreatedAt: created}},
			want: &adminv1.ReactivateTenantResponse{Tenant: &adminv1.Tenant{
				Id: "t1", Name: "Acme", Status: "active", TenantAdminCount: 1, MemberCount: 5, CreatedAt: timestamppb.New(created)}},
		},
		"empty": {out: &output.TenantReactivator{}, want: &adminv1.ReactivateTenantResponse{Tenant: &adminv1.Tenant{CreatedAt: timestamppb.New(time.Time{})}}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToReactivateTenantResponse(tc.out); !proto.Equal(got, tc.want) {
				t.Errorf("response = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestToTenantDeleterInput(t *testing.T) {
	type inputCase struct {
		token string
		req   *adminv1.DeleteTenantRequest
		want  input.TenantDeleter
	}
	tests := map[string]inputCase{
		"every field": {token: "tok", req: &adminv1.DeleteTenantRequest{TenantId: "t1", ConfirmName: "Acme"},
			want: input.TenantDeleter{Token: "tok", TenantID: "t1", ConfirmName: "Acme"}},
		"nil request": {},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToTenantDeleterInput(tc.token, tc.req); got != tc.want {
				t.Errorf("input = %+v, want %+v", got, tc.want)
			}
		})
	}
}
