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

// MemberRoleChangerService implements admin.MemberRoleChanger.
type MemberRoleChangerService struct {
	authorizer usecasehelper.Authorizer
	guard      usecasehelper.AccessWriteGuard
	activities gateway.ActivityRecorder
}

var _ admin.MemberRoleChanger = (*MemberRoleChangerService)(nil)

// NewMemberRoleChangerService builds the service.
func NewMemberRoleChangerService(authorizer usecasehelper.Authorizer, guard usecasehelper.AccessWriteGuard,
	activities gateway.ActivityRecorder) *MemberRoleChangerService {
	return &MemberRoleChangerService{authorizer: authorizer, guard: guard, activities: activities}
}

// ChangeMemberRole implements admin.MemberRoleChanger.
func (s *MemberRoleChangerService) ChangeMemberRole(ctx context.Context, in input.MemberRoleChanger) (*output.MemberRoleChanger, error) {
	actorID, err := s.authorizer.Authorize(ctx, in.Token, model.PermissionPlatformMembershipEdit, model.PlatformObject)
	if err != nil {
		return nil, err
	}
	membership := model.Membership{TenantID: in.TenantID, UserID: in.UserID, Role: model.Role(in.Role)}
	var out *output.MemberRoleChanger
	err = s.guard.Write(ctx, lockTenant(in.TenantID), func(ctx context.Context, repos gateway.Repositories) (*model.AccessChange, error) {
		if _, err := findTenant(ctx, repos.Tenants, in.TenantID); err != nil {
			return nil, err
		}
		member, err := repos.Memberships.FindMember(ctx, model.MembershipKey{TenantID: in.TenantID, UserID: in.UserID})
		if err != nil {
			return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("find member: %w", err))
		}
		if member == nil {
			return nil, apperror.ErrNotFound.WithMessage("member not found")
		}
		if err := keepsAdmin(ctx, repos.Memberships, in.TenantID, *member, membership.Role); err != nil {
			return nil, err
		}
		if err := repos.Memberships.SetRole(ctx, membership); err != nil {
			return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("set member role: %w", err))
		}
		member.Role = membership.Role
		out = &output.MemberRoleChanger{Member: toMember(*member)}
		return roleChange(membership)
	})
	if err != nil {
		return nil, err
	}
	s.activities.Record(ctx, model.Activity{ActorID: actorID, Action: model.ActionMembershipEdit,
		TargetID: in.UserID, TenantID: in.TenantID})
	return out, nil
}
