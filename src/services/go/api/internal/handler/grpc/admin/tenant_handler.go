// Package admin is the gRPC delivery of the platform admin's services.
package admin

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/admin/mapper"
	"github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/helper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin"
	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
)

// TenantUseCases are the operations TenantHandler serves.
type TenantUseCases struct {
	Members         admin.MemberLister
	Deleter         admin.TenantDeleter
	Reactivator     admin.TenantReactivator
	Suspender       admin.TenantSuspender
	Lister          admin.TenantLister
	Viewer          admin.TenantViewer
	Creator         admin.TenantCreator
	AssistantSetter admin.TenantAssistantSetter
	Renamer         admin.TenantRenamer
}

// TenantHandler serves adminv1.TenantService. An RPC it does not implement
// answers UNIMPLEMENTED.
type TenantHandler struct {
	adminv1.UnimplementedTenantServiceServer
	usecases  TenantUseCases
	validator helper.Validator
}

// NewTenantHandler builds the handler.
func NewTenantHandler(usecases TenantUseCases, validator helper.Validator) *TenantHandler {
	return &TenantHandler{usecases: usecases, validator: validator}
}

// ListTenants implements adminv1.TenantServiceServer.
func (h *TenantHandler) ListTenants(ctx context.Context, req *adminv1.ListTenantsRequest) (*adminv1.ListTenantsResponse, error) {
	in := mapper.ToTenantListerInput(helper.BearerToken(ctx), req)
	if err := h.validator.Validate(ctx, in); err != nil {
		return nil, err
	}
	out, err := h.usecases.Lister.ListTenants(ctx, in)
	if err != nil {
		return nil, err
	}
	return mapper.ToListTenantsResponse(out), nil
}

// GetTenant implements adminv1.TenantServiceServer.
func (h *TenantHandler) GetTenant(ctx context.Context, req *adminv1.GetTenantRequest) (*adminv1.GetTenantResponse, error) {
	in := mapper.ToTenantViewerInput(helper.BearerToken(ctx), req)
	if err := h.validator.Validate(ctx, in); err != nil {
		return nil, err
	}
	out, err := h.usecases.Viewer.GetTenant(ctx, in)
	if err != nil {
		return nil, err
	}
	return mapper.ToGetTenantResponse(out), nil
}

// CreateTenant implements adminv1.TenantServiceServer.
func (h *TenantHandler) CreateTenant(ctx context.Context, req *adminv1.CreateTenantRequest) (*adminv1.CreateTenantResponse, error) {
	in := mapper.ToTenantCreatorInput(helper.BearerToken(ctx), req)
	if err := h.validator.Validate(ctx, in); err != nil {
		return nil, err
	}
	out, err := h.usecases.Creator.CreateTenant(ctx, in)
	if err != nil {
		return nil, err
	}
	return mapper.ToCreateTenantResponse(out), nil
}

// RenameTenant implements adminv1.TenantServiceServer.
func (h *TenantHandler) RenameTenant(ctx context.Context, req *adminv1.RenameTenantRequest) (*adminv1.RenameTenantResponse, error) {
	in := mapper.ToTenantRenamerInput(helper.BearerToken(ctx), req)
	if err := h.validator.Validate(ctx, in); err != nil {
		return nil, err
	}
	out, err := h.usecases.Renamer.RenameTenant(ctx, in)
	if err != nil {
		return nil, err
	}
	return mapper.ToRenameTenantResponse(out), nil
}

// SetTenantAssistant implements adminv1.TenantServiceServer.
func (h *TenantHandler) SetTenantAssistant(ctx context.Context, req *adminv1.SetTenantAssistantRequest) (*adminv1.SetTenantAssistantResponse, error) {
	in := mapper.ToTenantAssistantSetterInput(helper.BearerToken(ctx), req)
	if err := h.validator.Validate(ctx, in); err != nil {
		return nil, err
	}
	out, err := h.usecases.AssistantSetter.SetTenantAssistant(ctx, in)
	if err != nil {
		return nil, err
	}
	return mapper.ToSetTenantAssistantResponse(out), nil
}

// SuspendTenant implements adminv1.TenantServiceServer.
func (h *TenantHandler) SuspendTenant(ctx context.Context, req *adminv1.SuspendTenantRequest) (*adminv1.SuspendTenantResponse, error) {
	in := mapper.ToTenantSuspenderInput(helper.BearerToken(ctx), req)
	if err := h.validator.Validate(ctx, in); err != nil {
		return nil, err
	}
	out, err := h.usecases.Suspender.SuspendTenant(ctx, in)
	if err != nil {
		return nil, err
	}
	return mapper.ToSuspendTenantResponse(out), nil
}

// ReactivateTenant implements adminv1.TenantServiceServer.
func (h *TenantHandler) ReactivateTenant(ctx context.Context, req *adminv1.ReactivateTenantRequest) (*adminv1.ReactivateTenantResponse, error) {
	in := mapper.ToTenantReactivatorInput(helper.BearerToken(ctx), req)
	if err := h.validator.Validate(ctx, in); err != nil {
		return nil, err
	}
	out, err := h.usecases.Reactivator.ReactivateTenant(ctx, in)
	if err != nil {
		return nil, err
	}
	return mapper.ToReactivateTenantResponse(out), nil
}

// DeleteTenant implements adminv1.TenantServiceServer.
func (h *TenantHandler) DeleteTenant(ctx context.Context, req *adminv1.DeleteTenantRequest) (*adminv1.DeleteTenantResponse, error) {
	in := mapper.ToTenantDeleterInput(helper.BearerToken(ctx), req)
	if err := h.validator.Validate(ctx, in); err != nil {
		return nil, err
	}
	if err := h.usecases.Deleter.DeleteTenant(ctx, in); err != nil {
		return nil, err
	}
	return &adminv1.DeleteTenantResponse{}, nil
}

// ListTenantMembers implements adminv1.TenantServiceServer.
func (h *TenantHandler) ListTenantMembers(ctx context.Context, req *adminv1.ListTenantMembersRequest) (*adminv1.ListTenantMembersResponse, error) {
	in := mapper.ToMemberListerInput(helper.BearerToken(ctx), req)
	if err := h.validator.Validate(ctx, in); err != nil {
		return nil, err
	}
	out, err := h.usecases.Members.ListTenantMembers(ctx, in)
	if err != nil {
		return nil, err
	}
	return mapper.ToListTenantMembersResponse(out), nil
}
