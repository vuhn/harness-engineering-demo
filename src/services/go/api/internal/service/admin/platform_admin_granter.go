package admin

import (
	"context"
	"fmt"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/service/helper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
	usecasehelper "github.com/vuhn/harness-engineering-demo/api/internal/usecase/helper"
)

// PlatformAdminGranterService implements admin.PlatformAdminGranter.
type PlatformAdminGranterService struct {
	authorizer usecasehelper.Authorizer
	guard      usecasehelper.AccessWriteGuard
	activities gateway.ActivityRecorder
}

var _ admin.PlatformAdminGranter = (*PlatformAdminGranterService)(nil)

// NewPlatformAdminGranterService builds the service.
func NewPlatformAdminGranterService(authorizer usecasehelper.Authorizer, guard usecasehelper.AccessWriteGuard,
	activities gateway.ActivityRecorder) *PlatformAdminGranterService {
	return &PlatformAdminGranterService{authorizer: authorizer, guard: guard, activities: activities}
}

// GrantPlatformAdmin implements admin.PlatformAdminGranter. The tuple is sent
// also for a user who is an admin already, which repairs what a failed commit
// left.
func (s *PlatformAdminGranterService) GrantPlatformAdmin(ctx context.Context, in input.PlatformAdminGranter) (*output.PlatformAdminGranter, error) {
	actorID, err := s.authorizer.Authorize(ctx, in.Token, model.PermissionPlatformAdminGrant, model.PlatformObject)
	if err != nil {
		return nil, fmt.Errorf("grant platform admin: %w", err)
	}
	var out output.PlatformAdminGranter
	err = s.guard.Write(ctx, lockPlatformAdmins(), func(ctx context.Context, repos gateway.Repositories) (*model.AccessChange, error) {
		if err := s.authorizer.Confirm(ctx, repos.Users, actorID, model.PermissionPlatformAdminGrant, model.PlatformObject); err != nil {
			return nil, err
		}
		user, err := findProfile(ctx, repos.Users, in.UserID)
		if err != nil {
			return nil, err
		}
		if user.Status != model.UserActive {
			return nil, apperror.ErrUserDeactivated
		}
		if err := repos.PlatformAdmins.Add(ctx, user.ID); err != nil {
			return nil, fmt.Errorf("add platform admin: %w", err)
		}
		user.PlatformAdmin = true
		out = output.PlatformAdminGranter{User: toUser(*user)}
		return &model.AccessChange{Writes: []model.AccessTuple{helper.PlatformAdminTuple(user.ID)}}, nil
	})
	if err != nil {
		return nil, fmt.Errorf("grant platform admin: %w", err)
	}
	s.activities.Record(ctx, model.Activity{ActorID: actorID, Action: model.ActionPlatformAdminGrant, TargetID: out.ID})
	return &out, nil
}
