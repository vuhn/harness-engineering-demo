package admin

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/handler/grpc/admin/mapper"
	"github.com/vuhn/harness-engineering-demo/api/handler/grpc/helper"
	"github.com/vuhn/harness-engineering-demo/api/usecase/admin"
	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
)

// UserHandler serves adminv1.UserService. An RPC it does not implement answers
// UNIMPLEMENTED.
type UserHandler struct {
	adminv1.UnimplementedUserServiceServer
	lister    admin.UserLister
	validator helper.Validator
}

// NewUserHandler builds the handler.
func NewUserHandler(lister admin.UserLister, validator helper.Validator) *UserHandler {
	return &UserHandler{lister: lister, validator: validator}
}

// ListUsers implements adminv1.UserServiceServer.
func (h *UserHandler) ListUsers(ctx context.Context, req *adminv1.ListUsersRequest) (*adminv1.ListUsersResponse, error) {
	in := mapper.ToUserListerInput(helper.BearerToken(ctx), req)
	if err := h.validator.Validate(ctx, in); err != nil {
		return nil, err
	}
	out, err := h.lister.ListUsers(ctx, in)
	if err != nil {
		return nil, err
	}
	return mapper.ToListUsersResponse(out), nil
}
