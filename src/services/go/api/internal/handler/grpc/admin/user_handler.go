package admin

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/admin/mapper"
	"github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/helper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin"
	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
)

// UserUseCases are the operations UserHandler serves.
type UserUseCases struct {
	Lister      admin.UserLister
	Viewer      admin.UserViewer
	Creator     admin.UserCreator
	Editor      admin.UserEditor
	Deactivator admin.UserDeactivator
	Reactivator admin.UserReactivator
}

// UserHandler serves adminv1.UserService.
type UserHandler struct {
	adminv1.UnimplementedUserServiceServer
	usecases  UserUseCases
	validator helper.Validator
}

// NewUserHandler builds the handler.
func NewUserHandler(usecases UserUseCases, validator helper.Validator) *UserHandler {
	return &UserHandler{usecases: usecases, validator: validator}
}

// ListUsers implements adminv1.UserServiceServer.
func (h *UserHandler) ListUsers(ctx context.Context, req *adminv1.ListUsersRequest) (*adminv1.ListUsersResponse, error) {
	in := mapper.ToUserListerInput(helper.BearerToken(ctx), req)
	if err := h.validator.Validate(ctx, in); err != nil {
		return nil, err
	}
	out, err := h.usecases.Lister.ListUsers(ctx, in)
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
	out, err := h.usecases.Viewer.GetUser(ctx, in)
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
	out, err := h.usecases.Creator.CreateUser(ctx, in)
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
	out, err := h.usecases.Editor.EditUser(ctx, in)
	if err != nil {
		return nil, err
	}
	return mapper.ToEditUserResponse(out), nil
}

// DeactivateUser implements adminv1.UserServiceServer.
func (h *UserHandler) DeactivateUser(ctx context.Context, req *adminv1.DeactivateUserRequest) (*adminv1.DeactivateUserResponse, error) {
	in := mapper.ToUserDeactivatorInput(helper.BearerToken(ctx), req)
	if err := h.validator.Validate(ctx, in); err != nil {
		return nil, err
	}
	out, err := h.usecases.Deactivator.DeactivateUser(ctx, in)
	if err != nil {
		return nil, err
	}
	return mapper.ToDeactivateUserResponse(out), nil
}

// ReactivateUser implements adminv1.UserServiceServer.
func (h *UserHandler) ReactivateUser(ctx context.Context, req *adminv1.ReactivateUserRequest) (*adminv1.ReactivateUserResponse, error) {
	in := mapper.ToUserReactivatorInput(helper.BearerToken(ctx), req)
	if err := h.validator.Validate(ctx, in); err != nil {
		return nil, err
	}
	out, err := h.usecases.Reactivator.ReactivateUser(ctx, in)
	if err != nil {
		return nil, err
	}
	return mapper.ToReactivateUserResponse(out), nil
}
