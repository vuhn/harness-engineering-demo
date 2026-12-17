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

// MemberAdderService implements admin.MemberAdder.
type MemberAdderService struct {
	authorizer usecasehelper.Authorizer
	guard      usecasehelper.AccessWriteGuard
	activities gateway.ActivityRecorder
}

var _ admin.MemberAdder = (*MemberAdderService)(nil)

// NewMemberAdderService builds the service.
func NewMemberAdderService(authorizer usecasehelper.Authorizer, guard usecasehelper.AccessWriteGuard,
	activities gateway.ActivityRecorder) *MemberAdderService {
	return &MemberAdderService{authorizer: authorizer, guard: guard, activities: activities}
}

// AddMember implements admin.MemberAdder. It never changes the role of someone
// who is a member already.
func (s *MemberAdderService) AddMember(ctx context.Context, in input.MemberAdder) (*output.MemberAdder, error) {
	actorID, err := s.authorizer.Authorize(ctx, in.Token, model.PermissionPlatformMembershipCreate, model.PlatformObject)
	if err != nil {
		return nil, err
	}
	membership := model.Membership{TenantID: in.TenantID, UserID: in.UserID, Role: model.Role(in.Role)}
	var out *output.MemberAdder
	err = s.guard.Write(ctx, lockTenant(in.TenantID), func(ctx context.Context, repos gateway.Repositories) (*model.AccessChange, error) {
		if _, err := findTenant(ctx, repos.Tenants, in.TenantID); err != nil {
			return nil, err
		}
		if err := requireActiveUser(ctx, repos.Users, in.UserID); err != nil {
			return nil, err
		}
		added, err := repos.Memberships.AddMember(ctx, membership)
		if err != nil {
			return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("add membership: %w", err))
		}
		if !added {
			return nil, apperror.ErrAlreadyExists.WithMessage("the user is already a member")
		}
		member, err := repos.Memberships.FindMember(ctx, model.MembershipKey{TenantID: in.TenantID, UserID: in.UserID})
		if err != nil {
			return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("find member: %w", err))
		}
		if member == nil {
			return nil, apperror.ErrInternal.WithCause(fmt.Errorf("the added member is not there"))
		}
		out = &output.MemberAdder{Member: toMember(*member)}
		return roleChange(membership)
	})
	if err != nil {
		return nil, err
	}
	s.activities.Record(ctx, model.Activity{ActorID: actorID, Action: model.ActionMembershipCreate,
		TargetID: in.UserID, TenantID: in.TenantID})
	return out, nil
}
