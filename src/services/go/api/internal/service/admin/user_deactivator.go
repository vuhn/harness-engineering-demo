package admin

import (
	"context"
	"fmt"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
	usecasehelper "github.com/vuhn/harness-engineering-demo/api/internal/usecase/helper"
)

// UserDeactivatorService implements admin.UserDeactivator.
type UserDeactivatorService struct {
	authorizer usecasehelper.Authorizer
	guard      usecasehelper.AccessWriteGuard
	activities gateway.ActivityRecorder
}

var _ admin.UserDeactivator = (*UserDeactivatorService)(nil)

// NewUserDeactivatorService builds the service.
func NewUserDeactivatorService(authorizer usecasehelper.Authorizer, guard usecasehelper.AccessWriteGuard,
	activities gateway.ActivityRecorder) *UserDeactivatorService {
	return &UserDeactivatorService{authorizer: authorizer, guard: guard, activities: activities}
}

// DeactivateUser implements admin.UserDeactivator. No tuple changes: the
// authorizer and sign-in read the status. The guard is used for its lock, which
// a revoke of the platform admin role also takes.
func (s *UserDeactivatorService) DeactivateUser(ctx context.Context, in input.UserDeactivator) (*output.UserDeactivator, error) {
	actorID, err := s.authorizer.Authorize(ctx, in.Token, model.PermissionPlatformUserDeactivate, model.PlatformObject)
	if err != nil {
		return nil, fmt.Errorf("deactivate user: %w", err)
	}
	var out output.UserDeactivator
	err = s.guard.Write(ctx, lockPlatformAdmins(), func(ctx context.Context, repos gateway.Repositories) (*model.AccessChange, error) {
		if err := s.authorizer.Confirm(ctx, repos.Users, actorID, model.PermissionPlatformUserDeactivate, model.PlatformObject); err != nil {
			return nil, err
		}
		user, err := findProfile(ctx, repos.Users, in.UserID)
		if err != nil {
			return nil, err
		}
		if err := keepsPlatformAdmin(ctx, repos.PlatformAdmins, *user); err != nil {
			return nil, err
		}
		user, err = repos.Users.SetUserStatus(ctx, user.ID, model.UserDeactivated)
		if err != nil {
			return nil, fmt.Errorf("set user status: %w", err)
		}
		if user == nil {
			return nil, apperror.ErrNotFound.WithMessage("user not found")
		}
		out = output.UserDeactivator{User: toUser(*user)}
		return nil, nil
	})
	if err != nil {
		return nil, fmt.Errorf("deactivate user: %w", err)
	}
	s.activities.Record(ctx, model.Activity{ActorID: actorID, Action: model.ActionUserDeactivate, TargetID: out.ID})
	return &out, nil
}
