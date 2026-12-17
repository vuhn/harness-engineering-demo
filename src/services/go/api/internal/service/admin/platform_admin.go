package admin

import (
	"context"
	"fmt"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
)

// lockPlatformAdmins is what a change of who the platform admins are, or of
// whether one of them is active, holds.
func lockPlatformAdmins() model.Locks {
	return model.Locks{Access: model.AccessLockShared, PlatformAdmins: true}
}

// findProfile returns the user; an unknown one is apperror.ErrNotFound.
func findProfile(ctx context.Context, users gateway.UserRepository, userID string) (*model.User, error) {
	user, err := users.FindUserProfile(ctx, userID)
	if err != nil {
		return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("find user: %w", err))
	}
	if user == nil {
		return nil, apperror.ErrNotFound.WithMessage("user not found")
	}
	return user, nil
}

// keepsPlatformAdmin refuses to revoke or deactivate the last active platform
// admin. The platform admins must be locked, so that two such changes take
// turns.
func keepsPlatformAdmin(ctx context.Context, admins gateway.PlatformAdminStore, user model.User) error {
	if !user.PlatformAdmin || user.Status != model.UserActive {
		return nil
	}
	active, err := admins.CountActive(ctx)
	if err != nil {
		return apperror.ErrUnavailable.WithCause(fmt.Errorf("count active platform admins: %w", err))
	}
	if active <= 1 {
		return apperror.ErrLastPlatformAdmin
	}
	return nil
}
