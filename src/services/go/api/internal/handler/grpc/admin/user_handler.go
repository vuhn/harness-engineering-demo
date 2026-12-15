package admin

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/admin/mapper"
	"github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/helper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin"
	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
)

// UserHandler serves adminv1.UserService. An RPC it does not implement answers
// UNIMPLEMENTED.
type UserHandler struct {
	adminv1.UnimplementedUserServiceServer
	lister    admin.UserLister
	viewer    admin.UserViewer
	creator   admin.UserCreator
	editor    admin.UserEditor
	validator helper.Validator
}

// NewUserHandler builds the handler.
func NewUserHandler(lister admin.UserLister, viewer admin.UserViewer, creator admin.UserCreator,
	editor admin.UserEditor, validator helper.Validator) *UserHandler {
	return &UserHandler{lister: lister, viewer: viewer, creator: creator, editor: editor, validator: validator}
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

// GetUser implements adminv1.UserServiceServer.
func (h *UserHandler) GetUser(ctx context.Context, req *adminv1.GetUserRequest) (*adminv1.GetUserResponse, error) {
	in := mapper.ToUserViewerInput(helper.BearerToken(ctx), req)
	if err := h.validator.Validate(ctx, in); err != nil {
		return nil, err
	}
	out, err := h.viewer.GetUser(ctx, in)
	if err != nil {
		return nil, err
	}
	return mapper.ToGetUserResponse(out), nil
}

// CreateUser implements adminv1.UserServiceServer.
func (h *UserHandler) CreateUser(ctx context.Context, req *adminv1.CreateUserRequest) (*adminv1.CreateUserResponse, error) {
	in := mapper.ToUserCreatorInput(helper.BearerToken(ctx), req)
	if err := h.validator.Validate(ctx, in); err != nil {
		return nil, err
	}
	out, err := h.creator.CreateUser(ctx, in)
	if err != nil {
		return nil, err
	}
	return mapper.ToCreateUserResponse(out), nil
}

// EditUser implements adminv1.UserServiceServer.
func (h *UserHandler) EditUser(ctx context.Context, req *adminv1.EditUserRequest) (*adminv1.EditUserResponse, error) {
	in := mapper.ToUserEditorInput(helper.BearerToken(ctx), req)
	if err := h.validator.Validate(ctx, in); err != nil {
		return nil, err
	}
	out, err := h.editor.EditUser(ctx, in)
	if err != nil {
		return nil, err
	}
	return mapper.ToEditUserResponse(out), nil
}
