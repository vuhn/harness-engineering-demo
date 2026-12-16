// Package mapper converts the messages of the platform admin's services.
package mapper

import (
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
)

// ToTenantListerInput maps the request and the caller's token to the usecase input.
func ToTenantListerInput(token string, req *adminv1.ListTenantsRequest) input.TenantLister {
	return input.TenantLister{
		Token:     token,
		Status:    req.GetStatus(),
		PageSize:  int(req.GetPageSize()),
		PageToken: req.GetPageToken(),
	}
}

// ToListTenantsResponse maps the usecase output to the response.
func ToListTenantsResponse(out *output.TenantLister) *adminv1.ListTenantsResponse {
	res := &adminv1.ListTenantsResponse{NextPageToken: out.NextPageToken}
	for _, t := range out.Tenants {
		res.Tenants = append(res.Tenants, toTenant(t))
	}
	return res
}

func toTenant(t output.Tenant) *adminv1.Tenant {
	return &adminv1.Tenant{
		Id:               t.ID,
		Name:             t.Name,
		Status:           t.Status,
		TenantAdminCount: int32(t.TenantAdminCount),
		MemberCount:      int32(t.MemberCount),
		CreatedAt:        timestamppb.New(t.CreatedAt),
	}
}

// ToTenantViewerInput maps the request and the caller's token to the usecase input.
func ToTenantViewerInput(token string, req *adminv1.GetTenantRequest) input.TenantViewer {
	return input.TenantViewer{Token: token, TenantID: canonicalID(req.GetTenantId())}
}

// ToGetTenantResponse maps the usecase output to the response.
func ToGetTenantResponse(out *output.TenantViewer) *adminv1.GetTenantResponse {
	return &adminv1.GetTenantResponse{Tenant: toTenant(out.Tenant), AssistantEnabled: out.AssistantEnabled}
}

// ToTenantCreatorInput maps the request and the caller's token to the usecase input.
func ToTenantCreatorInput(token string, req *adminv1.CreateTenantRequest) input.TenantCreator {
	return input.TenantCreator{Token: token, Name: req.GetName(), AdminUserID: canonicalID(req.GetAdminUserId())}
}

// ToCreateTenantResponse maps the usecase output to the response.
func ToCreateTenantResponse(out *output.TenantCreator) *adminv1.CreateTenantResponse {
	return &adminv1.CreateTenantResponse{Tenant: toTenant(out.Tenant)}
}

// ToTenantRenamerInput maps the request and the caller's token to the usecase input.
func ToTenantRenamerInput(token string, req *adminv1.RenameTenantRequest) input.TenantRenamer {
	return input.TenantRenamer{Token: token, TenantID: canonicalID(req.GetTenantId()), Name: req.GetName()}
}

// ToRenameTenantResponse maps the usecase output to the response.
func ToRenameTenantResponse(out *output.TenantRenamer) *adminv1.RenameTenantResponse {
	return &adminv1.RenameTenantResponse{Tenant: toTenant(out.Tenant)}
}

// ToTenantAssistantSetterInput maps the request and the caller's token to the usecase input.
func ToTenantAssistantSetterInput(token string, req *adminv1.SetTenantAssistantRequest) input.TenantAssistantSetter {
	return input.TenantAssistantSetter{Token: token, TenantID: canonicalID(req.GetTenantId()), Enabled: req.GetEnabled()}
}

// ToSetTenantAssistantResponse maps the usecase output to the response.
func ToSetTenantAssistantResponse(out *output.TenantAssistantSetter) *adminv1.SetTenantAssistantResponse {
	return &adminv1.SetTenantAssistantResponse{Tenant: toTenant(out.Tenant)}
}

// ToTenantSuspenderInput maps the request and the caller's token to the usecase input.
func ToTenantSuspenderInput(token string, req *adminv1.SuspendTenantRequest) input.TenantSuspender {
	return input.TenantSuspender{Token: token, TenantID: canonicalID(req.GetTenantId())}
}

// ToSuspendTenantResponse maps the usecase output to the response.
func ToSuspendTenantResponse(out *output.TenantSuspender) *adminv1.SuspendTenantResponse {
	return &adminv1.SuspendTenantResponse{Tenant: toTenant(out.Tenant)}
}

// ToTenantReactivatorInput maps the request and the caller's token to the usecase input.
func ToTenantReactivatorInput(token string, req *adminv1.ReactivateTenantRequest) input.TenantReactivator {
	return input.TenantReactivator{Token: token, TenantID: canonicalID(req.GetTenantId())}
}

// ToReactivateTenantResponse maps the usecase output to the response.
func ToReactivateTenantResponse(out *output.TenantReactivator) *adminv1.ReactivateTenantResponse {
	return &adminv1.ReactivateTenantResponse{Tenant: toTenant(out.Tenant)}
}

// ToTenantDeleterInput maps the request and the caller's token to the usecase input.
func ToTenantDeleterInput(token string, req *adminv1.DeleteTenantRequest) input.TenantDeleter {
	return input.TenantDeleter{Token: token, TenantID: canonicalID(req.GetTenantId()), ConfirmName: req.GetConfirmName()}
}
