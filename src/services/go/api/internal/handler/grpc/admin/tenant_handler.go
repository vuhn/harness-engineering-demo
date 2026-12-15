// Package admin is the gRPC delivery of the platform admin's services.
package admin

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/admin/mapper"
	"github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/helper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin"
	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
)

// TenantHandler serves adminv1.TenantService. An RPC it does not implement
// answers UNIMPLEMENTED.
type TenantHandler struct {
	adminv1.UnimplementedTenantServiceServer
	lister    admin.TenantLister
	viewer    admin.TenantViewer
	validator helper.Validator
}

// NewTenantHandler builds the handler.
func NewTenantHandler(lister admin.TenantLister, viewer admin.TenantViewer, validator helper.Validator) *TenantHandler {
	return &TenantHandler{lister: lister, viewer: viewer, validator: validator}
}

// ListTenants implements adminv1.TenantServiceServer.
func (h *TenantHandler) ListTenants(ctx context.Context, req *adminv1.ListTenantsRequest) (*adminv1.ListTenantsResponse, error) {
	in := mapper.ToTenantListerInput(helper.BearerToken(ctx), req)
	if err := h.validator.Validate(ctx, in); err != nil {
		return nil, err
	}
	out, err := h.lister.ListTenants(ctx, in)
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
	out, err := h.viewer.GetTenant(ctx, in)
	if err != nil {
		return nil, err
	}
	return mapper.ToGetTenantResponse(out), nil
}
