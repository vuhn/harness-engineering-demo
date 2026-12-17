package admin

import (
	"context"
	"fmt"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	usecasehelper "github.com/vuhn/harness-engineering-demo/api/internal/usecase/helper"
)

// MemberRemoverService implements admin.MemberRemover.
type MemberRemoverService struct {
	authorizer usecasehelper.Authorizer
	guard      usecasehelper.AccessWriteGuard
	activities gateway.ActivityRecorder
}

var _ admin.MemberRemover = (*MemberRemoverService)(nil)

// NewMemberRemoverService builds the service.
func NewMemberRemoverService(authorizer usecasehelper.Authorizer, guard usecasehelper.AccessWriteGuard,
	activities gateway.ActivityRecorder) *MemberRemoverService {
	return &MemberRemoverService{authorizer: authorizer, guard: guard, activities: activities}
}

// RemoveMember implements admin.MemberRemover. For a user who is not a member the
// tuples are still removed, which repairs what a failed commit left, and the
// answer is apperror.ErrNotFound.
func (s *MemberRemoverService) RemoveMember(ctx context.Context, in input.MemberRemover) error {
	actorID, err := s.authorizer.Authorize(ctx, in.Token, model.PermissionPlatformMembershipDelete, model.PlatformObject)
	if err != nil {
		return err
	}
	key := model.MembershipKey{TenantID: in.TenantID, UserID: in.UserID}
	found := false
	err = s.guard.Write(ctx, lockTenant(in.TenantID), func(ctx context.Context, repos gateway.Repositories) (*model.AccessChange, error) {
		if _, err := findTenant(ctx, repos.Tenants, in.TenantID); err != nil {
			return nil, err
		}
		member, err := repos.Memberships.FindMember(ctx, key)
		if err != nil {
			return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("find member: %w", err))
		}
		if found = member != nil; found {
			if err := keepsAdmin(ctx, repos.Memberships, in.TenantID, *member, ""); err != nil {
				return nil, err
			}
			if err := repos.Memberships.RemoveMember(ctx, key); err != nil {
				return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("remove membership: %w", err))
			}
		}
		return &model.AccessChange{Deletes: memberTuples(in.TenantID, in.UserID)}, nil
	})
	if err != nil {
		return err
	}
	if !found {
		return apperror.ErrNotFound.WithMessage("member not found")
	}
	s.activities.Record(ctx, model.Activity{ActorID: actorID, Action: model.ActionMembershipDelete,
		TargetID: in.UserID, TenantID: in.TenantID})
	return nil
}
