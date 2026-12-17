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

// PlatformAdminRevokerService implements admin.PlatformAdminRevoker.
type PlatformAdminRevokerService struct {
	authorizer usecasehelper.Authorizer
	guard      usecasehelper.AccessWriteGuard
	activities gateway.ActivityRecorder
}

var _ admin.PlatformAdminRevoker = (*PlatformAdminRevokerService)(nil)

// NewPlatformAdminRevokerService builds the service.
func NewPlatformAdminRevokerService(authorizer usecasehelper.Authorizer, guard usecasehelper.AccessWriteGuard,
	activities gateway.ActivityRecorder) *PlatformAdminRevokerService {
	return &PlatformAdminRevokerService{authorizer: authorizer, guard: guard, activities: activities}
}

// RevokePlatformAdmin implements admin.PlatformAdminRevoker. For a user who is
// not an admin the tuple is still removed, which repairs what a failed commit
// left.
func (s *PlatformAdminRevokerService) RevokePlatformAdmin(ctx context.Context, in input.PlatformAdminRevoker) (*output.PlatformAdminRevoker, error) {
	actorID, err := s.authorizer.Authorize(ctx, in.Token, model.PermissionPlatformAdminRevoke, model.PlatformObject)
	if err != nil {
		return nil, err
	}
	var out output.PlatformAdminRevoker
	err = s.guard.Write(ctx, lockPlatformAdmins(), func(ctx context.Context, repos gateway.Repositories) (*model.AccessChange, error) {
		if err := s.authorizer.Confirm(ctx, repos.Users, actorID, model.PermissionPlatformAdminRevoke, model.PlatformObject); err != nil {
			return nil, err
		}
		user, err := findProfile(ctx, repos.Users, in.UserID)
		if err != nil {
			return nil, err
		}
		if err := keepsPlatformAdmin(ctx, repos.PlatformAdmins, *user); err != nil {
			return nil, err
		}
		if user.PlatformAdmin {
			if err := repos.PlatformAdmins.Remove(ctx, user.ID); err != nil {
				return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("remove platform admin: %w", err))
			}
			user.PlatformAdmin = false
		}
		out = output.PlatformAdminRevoker{User: toUser(*user)}
		return &model.AccessChange{Deletes: []model.AccessTuple{helper.PlatformAdminTuple(user.ID)}}, nil
	})
	if err != nil {
		return nil, err
	}
	s.activities.Record(ctx, model.Activity{ActorID: actorID, Action: model.ActionPlatformAdminRevoke, TargetID: out.ID})
	return &out, nil
}
