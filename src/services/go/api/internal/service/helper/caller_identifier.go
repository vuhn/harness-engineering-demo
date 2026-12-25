package helper

import (
	"context"
	"fmt"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	usecasehelper "github.com/vuhn/harness-engineering-demo/api/internal/usecase/helper"
)

// TokenCallerIdentifier implements usecase/helper.CallerIdentifier: the token,
// then the status of its user.
type TokenCallerIdentifier struct {
	tokens gateway.TokenVerifier
	users  gateway.UserRepository
}

var _ usecasehelper.CallerIdentifier = (*TokenCallerIdentifier)(nil)

// NewTokenCallerIdentifier builds the identifier.
func NewTokenCallerIdentifier(tokens gateway.TokenVerifier, users gateway.UserRepository) *TokenCallerIdentifier {
	return &TokenCallerIdentifier{tokens: tokens, users: users}
}

// Identify implements usecase/helper.CallerIdentifier.
func (i *TokenCallerIdentifier) Identify(ctx context.Context, token string) (string, error) {
	userID, err := i.tokens.VerifyToken(ctx, token)
	if err != nil || userID == "" {
		return "", apperror.ErrUnauthenticated
	}
	// read on every request, so that deactivating takes effect at once
	user, err := i.users.FindUserByID(ctx, userID)
	if err != nil {
		return "", apperror.ErrUnavailable.WithCause(fmt.Errorf("identify caller: find user: %w", err))
	}
	if user == nil || user.Status != model.UserActive {
		return "", apperror.ErrUnauthenticated
	}
	return user.ID, nil
}
