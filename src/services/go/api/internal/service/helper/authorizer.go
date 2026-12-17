// Package helper holds business rules shared by several services.
package helper

import (
	"context"
	"fmt"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	usecasehelper "github.com/vuhn/harness-engineering-demo/api/internal/usecase/helper"
)

// PermissionAuthorizer implements usecase/helper.Authorizer: the token, then the
// status of its user, then the permission.
type PermissionAuthorizer struct {
	tokens gateway.TokenVerifier
	users  gateway.UserRepository
	access gateway.AccessChecker
}

var _ usecasehelper.Authorizer = (*PermissionAuthorizer)(nil)

// NewPermissionAuthorizer builds the authorizer.
func NewPermissionAuthorizer(tokens gateway.TokenVerifier, users gateway.UserRepository,
	access gateway.AccessChecker) *PermissionAuthorizer {
	return &PermissionAuthorizer{tokens: tokens, users: users, access: access}
}

// Authorize implements usecase/helper.Authorizer.
func (a *PermissionAuthorizer) Authorize(ctx context.Context, token string, permission model.Permission,
	object model.Object) (string, error) {
	userID, err := a.tokens.VerifyToken(ctx, token)
	if err != nil || userID == "" {
		return "", apperror.ErrUnauthenticated
	}
	if err := a.Confirm(ctx, a.users, userID, permission, object); err != nil {
		return "", err
	}
	return userID, nil
}

// Confirm implements usecase/helper.Authorizer. Only the last line allows.
func (a *PermissionAuthorizer) Confirm(ctx context.Context, users gateway.UserRepository, userID string,
	permission model.Permission, object model.Object) error {
	// read on every request, so that deactivating takes effect at once
	user, err := users.FindUserByID(ctx, userID)
	if err != nil {
		return apperror.ErrUnavailable.WithCause(fmt.Errorf("authorize: find user: %w", err))
	}
	if user == nil || user.Status != model.UserActive {
		return apperror.ErrUnauthenticated
	}
	allowed, err := a.access.Check(ctx, user.ID, permission, object)
	if err != nil {
		return apperror.ErrUnavailable.WithCause(fmt.Errorf("authorize: check permission: %w", err))
	}
	if !allowed {
		return apperror.ErrPermissionDenied
	}
	return nil
}
