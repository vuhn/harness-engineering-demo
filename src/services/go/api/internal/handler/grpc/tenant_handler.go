package grpchandler

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/helper"
	"github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/mapper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

// TenantHandler serves apiv1.TenantService.
type TenantHandler struct {
	apiv1.UnimplementedTenantServiceServer
	lister    usecase.MyTenantLister
	validator helper.Validator
}

// NewTenantHandler builds the handler.
func NewTenantHandler(lister usecase.MyTenantLister, validator helper.Validator) *TenantHandler {
	return &TenantHandler{lister: lister, validator: validator}
}

// ListMyTenants implements apiv1.TenantServiceServer.
func (h *TenantHandler) ListMyTenants(ctx context.Context, req *apiv1.ListMyTenantsRequest) (*apiv1.ListMyTenantsResponse, error) {
	in := mapper.ToMyTenantListerInput(helper.BearerToken(ctx), req)
	if err := h.validator.Validate(ctx, in); err != nil {
		return nil, err
	}
	out, err := h.lister.ListMyTenants(ctx, in)
	if err != nil {
		return nil, err
	}
	return mapper.ToListMyTenantsResponse(out), nil
}
