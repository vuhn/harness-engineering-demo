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
	users      gateway.UserRepository
	activities gateway.ActivityRecorder
}

var _ admin.UserReactivator = (*UserReactivatorService)(nil)

// NewUserReactivatorService builds the service.
func NewUserReactivatorService(authorizer usecasehelper.Authorizer, users gateway.UserRepository,
	activities gateway.ActivityRecorder) *UserReactivatorService {
	return &UserReactivatorService{authorizer: authorizer, users: users, activities: activities}
}

// ReactivateUser implements admin.UserReactivator. It needs no lock: it can only
// add an active platform admin, never take the last one away.
func (s *UserReactivatorService) ReactivateUser(ctx context.Context, in input.UserReactivator) (*output.UserReactivator, error) {
	actorID, err := s.authorizer.Authorize(ctx, in.Token, model.PermissionPlatformUserReactivate, model.PlatformObject)
	if err != nil {
		return nil, fmt.Errorf("reactivate user: %w", err)
	}
	user, err := s.users.SetUserStatus(ctx, in.UserID, model.UserActive)
	if err != nil {
		return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("reactivate user: %w", err))
	}
	if user == nil {
		return nil, apperror.ErrNotFound.WithMessage("user not found")
	}
	s.activities.Record(ctx, model.Activity{ActorID: actorID, Action: model.ActionUserReactivate, TargetID: user.ID})
	return &output.UserReactivator{User: toUser(*user)}, nil
}
