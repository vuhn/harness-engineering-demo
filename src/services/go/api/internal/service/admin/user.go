package admin

import (
	"context"
	"fmt"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
)

func toUser(u model.User) output.User {
	return output.User{
		ID:            u.ID,
		Username:      u.Username,
		DisplayName:   u.DisplayName,
		Status:        string(u.Status),
		PlatformAdmin: u.PlatformAdmin,
		CreatedAt:     u.CreatedAt,
	}
}

// requireActiveUser refuses a user who is unknown or deactivated: neither is
// given access.
func requireActiveUser(ctx context.Context, users gateway.UserRepository, userID string) error {
	user, err := users.FindUserByID(ctx, userID)
	if err != nil {
		return apperror.ErrUnavailable.WithCause(fmt.Errorf("find user: %w", err))
	}
	if user == nil {
		return apperror.ErrNotFound.WithMessage("user not found")
	}
	if user.Status != model.UserActive {
		return apperror.ErrUserDeactivated
	}
	return nil
}
