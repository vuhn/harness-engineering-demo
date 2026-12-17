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

// TenantCreatorService implements admin.TenantCreator.
type TenantCreatorService struct {
	authorizer usecasehelper.Authorizer
	guard      usecasehelper.AccessWriteGuard
	activities gateway.ActivityRecorder
}

var _ admin.TenantCreator = (*TenantCreatorService)(nil)

// NewTenantCreatorService builds the service.
func NewTenantCreatorService(authorizer usecasehelper.Authorizer, guard usecasehelper.AccessWriteGuard,
	activities gateway.ActivityRecorder) *TenantCreatorService {
	return &TenantCreatorService{authorizer: authorizer, guard: guard, activities: activities}
}

// CreateTenant implements admin.TenantCreator. The tenant, its root item, its
// first member and their tuples are stored together or not at all.
func (s *TenantCreatorService) CreateTenant(ctx context.Context, in input.TenantCreator) (*output.TenantCreator, error) {
	actorID, err := s.authorizer.Authorize(ctx, in.Token, model.PermissionPlatformTenantCreate, model.PlatformObject)
	if err != nil {
		return nil, err
	}
	var tenant *model.Tenant
	locks := model.Locks{Access: model.AccessLockShared}
	err = s.guard.Write(ctx, locks, func(ctx context.Context, repos gateway.Repositories) (*model.AccessChange, error) {
		if err := requireActiveUser(ctx, repos.Users, in.AdminUserID); err != nil {
			return nil, err
		}
		tenant, err = repos.Tenants.CreateTenant(ctx, model.CreateTenantParams{Name: in.Name, AdminUserID: in.AdminUserID})
		if err != nil {
			return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("create tenant: %w", err))
		}
		member, err := helper.MembershipTuple(model.Membership{TenantID: tenant.ID, UserID: in.AdminUserID, Role: model.RoleTenantAdmin})
		if err != nil {
			return nil, err
		}
		tuples := helper.TenantTuples(model.TenantAccess{TenantID: tenant.ID, Status: tenant.Status})
		return &model.AccessChange{Writes: append(tuples, *member)}, nil
	})
	if err != nil {
		return nil, err
	}
	s.activities.Record(ctx, model.Activity{ActorID: actorID, Action: model.ActionTenantCreate,
		TargetID: tenant.ID, TenantID: tenant.ID})
	return &output.TenantCreator{Tenant: toTenant(*tenant, model.MemberCounts{Admins: 1, Members: 1})}, nil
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
