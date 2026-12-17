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

// TenantDeleterService implements admin.TenantDeleter.
type TenantDeleterService struct {
	authorizer usecasehelper.Authorizer
	guard      usecasehelper.AccessWriteGuard
	activities gateway.ActivityRecorder
}

var _ admin.TenantDeleter = (*TenantDeleterService)(nil)

// NewTenantDeleterService builds the service.
func NewTenantDeleterService(authorizer usecasehelper.Authorizer, guard usecasehelper.AccessWriteGuard,
	activities gateway.ActivityRecorder) *TenantDeleterService {
	return &TenantDeleterService{authorizer: authorizer, guard: guard, activities: activities}
}

// DeleteTenant implements admin.TenantDeleter. The name is compared with the
// locked record, so that a rename cannot slip in between.
func (s *TenantDeleterService) DeleteTenant(ctx context.Context, in input.TenantDeleter) error {
	actorID, err := s.authorizer.Authorize(ctx, in.Token, model.PermissionPlatformTenantDelete, model.PlatformObject)
	if err != nil {
		return err
	}
	err = s.guard.Write(ctx, lockTenant(in.TenantID), func(ctx context.Context, repos gateway.Repositories) (*model.AccessChange, error) {
		tenant, err := findTenant(ctx, repos.Tenants, in.TenantID)
		if err != nil {
			return nil, err
		}
		if in.ConfirmName != tenant.Name {
			return nil, apperror.ErrInvalidInput.WithMessage("the name does not match the tenant")
		}
		if err := repos.Tenants.SetStatus(ctx, tenant.ID, model.TenantDeleted); err != nil {
			return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("set tenant status: %w", err))
		}
		return &model.AccessChange{Deletes: activeTuple(tenant.ID)}, nil
	})
	if err != nil {
		return err
	}
	s.activities.Record(ctx, model.Activity{ActorID: actorID, Action: model.ActionTenantDelete,
		TargetID: in.TenantID, TenantID: in.TenantID})
	return nil
}
