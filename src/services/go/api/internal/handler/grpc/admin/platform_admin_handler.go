package admin

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/admin/mapper"
	"github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/helper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin"
	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
)

// PlatformAdminUseCases are the operations PlatformAdminHandler serves.
type PlatformAdminUseCases struct {
	Granter admin.PlatformAdminGranter
	Revoker admin.PlatformAdminRevoker
}

// PlatformAdminHandler serves adminv1.PlatformAdminService.
type PlatformAdminHandler struct {
	adminv1.UnimplementedPlatformAdminServiceServer
	usecases  PlatformAdminUseCases
	validator helper.Validator
}

// NewPlatformAdminHandler builds the handler.
func NewPlatformAdminHandler(usecases PlatformAdminUseCases, validator helper.Validator) *PlatformAdminHandler {
	return &PlatformAdminHandler{usecases: usecases, validator: validator}
}

// GrantPlatformAdmin implements adminv1.PlatformAdminServiceServer.
func (h *PlatformAdminHandler) GrantPlatformAdmin(ctx context.Context, req *adminv1.GrantPlatformAdminRequest) (*adminv1.GrantPlatformAdminResponse, error) {
	in := mapper.ToPlatformAdminGranterInput(helper.BearerToken(ctx), req)
	if err := h.validator.Validate(ctx, in); err != nil {
		return nil, err
	}
	out, err := h.usecases.Granter.GrantPlatformAdmin(ctx, in)
	if err != nil {
		return nil, err
	}
	return mapper.ToGrantPlatformAdminResponse(out), nil
}

// RevokePlatformAdmin implements adminv1.PlatformAdminServiceServer.
func (h *PlatformAdminHandler) RevokePlatformAdmin(ctx context.Context, req *adminv1.RevokePlatformAdminRequest) (*adminv1.RevokePlatformAdminResponse, error) {
	in := mapper.ToPlatformAdminRevokerInput(helper.BearerToken(ctx), req)
	if err := h.validator.Validate(ctx, in); err != nil {
		return nil, err
	}
	out, err := h.usecases.Revoker.RevokePlatformAdmin(ctx, in)
	if err != nil {
		return nil, err
	}
	return mapper.ToRevokePlatformAdminResponse(out), nil
}
