package admin

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/admin/mapper"
	"github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/helper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin"
	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
)

// MembershipUseCases are the operations MembershipHandler serves.
type MembershipUseCases struct {
	Adder   admin.MemberAdder
	Changer admin.MemberRoleChanger
	Remover admin.MemberRemover
}

// MembershipHandler serves adminv1.MembershipService.
type MembershipHandler struct {
	adminv1.UnimplementedMembershipServiceServer
	usecases  MembershipUseCases
	validator helper.Validator
}

// NewMembershipHandler builds the handler.
func NewMembershipHandler(usecases MembershipUseCases, validator helper.Validator) *MembershipHandler {
	return &MembershipHandler{usecases: usecases, validator: validator}
}

// AddMember implements adminv1.MembershipServiceServer.
func (h *MembershipHandler) AddMember(ctx context.Context, req *adminv1.AddMemberRequest) (*adminv1.AddMemberResponse, error) {
	in := mapper.ToMemberAdderInput(helper.BearerToken(ctx), req)
	if err := h.validator.Validate(ctx, in); err != nil {
		return nil, err
	}
	out, err := h.usecases.Adder.AddMember(ctx, in)
	if err != nil {
		return nil, err
	}
	return mapper.ToAddMemberResponse(out), nil
}

// ChangeMemberRole implements adminv1.MembershipServiceServer.
func (h *MembershipHandler) ChangeMemberRole(ctx context.Context, req *adminv1.ChangeMemberRoleRequest) (*adminv1.ChangeMemberRoleResponse, error) {
	in := mapper.ToMemberRoleChangerInput(helper.BearerToken(ctx), req)
	if err := h.validator.Validate(ctx, in); err != nil {
		return nil, err
	}
	out, err := h.usecases.Changer.ChangeMemberRole(ctx, in)
	if err != nil {
		return nil, err
	}
	return mapper.ToChangeMemberRoleResponse(out), nil
}

// RemoveMember implements adminv1.MembershipServiceServer.
func (h *MembershipHandler) RemoveMember(ctx context.Context, req *adminv1.RemoveMemberRequest) (*adminv1.RemoveMemberResponse, error) {
	in := mapper.ToMemberRemoverInput(helper.BearerToken(ctx), req)
	if err := h.validator.Validate(ctx, in); err != nil {
		return nil, err
	}
	if err := h.usecases.Remover.RemoveMember(ctx, in); err != nil {
		return nil, err
	}
	return &adminv1.RemoveMemberResponse{}, nil
}
