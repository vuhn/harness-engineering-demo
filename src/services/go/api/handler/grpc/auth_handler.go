package grpchandler

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/vuhn/harness-engineering-demo/api/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/handler/grpc/helper"
	"github.com/vuhn/harness-engineering-demo/api/handler/grpc/mapper"
	"github.com/vuhn/harness-engineering-demo/api/usecase"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

// AuthHandler serves apiv1.AuthService.
type AuthHandler struct {
	apiv1.UnimplementedAuthServiceServer
	signIn    usecase.PasswordSignIn
	validator helper.Validator
}

// NewAuthHandler builds the handler.
func NewAuthHandler(signIn usecase.PasswordSignIn, validator helper.Validator) *AuthHandler {
	return &AuthHandler{signIn: signIn, validator: validator}
}

// SignIn implements apiv1.AuthServiceServer. It is public.
func (h *AuthHandler) SignIn(ctx context.Context, req *apiv1.SignInRequest) (*apiv1.SignInResponse, error) {
	in := mapper.ToPasswordSignInInput(helper.ClientAddress(ctx), req)
	if err := h.validator.Validate(ctx, in); err != nil {
		return nil, helper.ToStatus(err)
	}
	out, err := h.signIn.SignIn(ctx, in)
	// one message, whatever was wrong
	if errors.Is(err, model.ErrUnauthenticated) {
		return nil, status.Error(codes.Unauthenticated, "invalid username or password")
	}
	if err != nil {
		return nil, helper.ToStatus(err)
	}
	return mapper.ToSignInResponse(out), nil
}
