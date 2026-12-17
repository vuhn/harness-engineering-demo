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

// UserReactivatorService implements admin.UserReactivator.
type UserReactivatorService struct {
	authorizer usecasehelper.Authorizer
	guard      usecasehelper.AccessWriteGuard
	activities gateway.ActivityRecorder
}

var _ admin.UserReactivator = (*UserReactivatorService)(nil)

// NewUserReactivatorService builds the service.
func NewUserReactivatorService(authorizer usecasehelper.Authorizer, guard usecasehelper.AccessWriteGuard,
	activities gateway.ActivityRecorder) *UserReactivatorService {
	return &UserReactivatorService{authorizer: authorizer, guard: guard, activities: activities}
}

// ReactivateUser implements admin.UserReactivator. No tuple changes. It takes the
// lock of the platform admins so that a caller who is being deactivated or
// revoked cannot reactivate, themselves included.
func (s *UserReactivatorService) ReactivateUser(ctx context.Context, in input.UserReactivator) (*output.UserReactivator, error) {
	actorID, err := s.authorizer.Authorize(ctx, in.Token, model.PermissionPlatformUserReactivate, model.PlatformObject)
	if err != nil {
		return nil, fmt.Errorf("reactivate user: %w", err)
	}
	var out output.UserReactivator
	err = s.guard.Write(ctx, lockPlatformAdmins(), func(ctx context.Context, repos gateway.Repositories) (*model.AccessChange, error) {
		if err := s.authorizer.Confirm(ctx, repos.Users, actorID, model.PermissionPlatformUserReactivate, model.PlatformObject); err != nil {
			return nil, err
		}
		user, err := repos.Users.SetUserStatus(ctx, in.UserID, model.UserActive)
		if err != nil {
			return nil, fmt.Errorf("set user status: %w", err)
		}
		if user == nil {
			return nil, apperror.ErrNotFound.WithMessage("user not found")
		}
		out = output.UserReactivator{User: toUser(*user)}
		return nil, nil
	})
	if err != nil {
		return nil, fmt.Errorf("reactivate user: %w", err)
	}
	s.activities.Record(ctx, model.Activity{ActorID: actorID, Action: model.ActionUserReactivate, TargetID: out.ID})
	return &out, nil
}
