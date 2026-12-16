package admin

import (
	"context"
	"fmt"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
	usecasehelper "github.com/vuhn/harness-engineering-demo/api/internal/usecase/helper"
)

// TenantReactivatorService implements admin.TenantReactivator.
type TenantReactivatorService struct {
	authorizer usecasehelper.Authorizer
	guard      usecasehelper.AccessWriteGuard
	activities gateway.ActivityRecorder
}

var _ admin.TenantReactivator = (*TenantReactivatorService)(nil)

// NewTenantReactivatorService builds the service.
func NewTenantReactivatorService(authorizer usecasehelper.Authorizer, guard usecasehelper.AccessWriteGuard,
	activities gateway.ActivityRecorder) *TenantReactivatorService {
	return &TenantReactivatorService{authorizer: authorizer, guard: guard, activities: activities}
}

// ReactivateTenant implements admin.TenantReactivator.
func (s *TenantReactivatorService) ReactivateTenant(ctx context.Context, in input.TenantReactivator) (*output.TenantReactivator, error) {
	actorID, err := s.authorizer.Authorize(ctx, in.Token, model.PermissionPlatformTenantReactivate, model.PlatformObject)
	if err != nil {
		return nil, fmt.Errorf("reactivate tenant: %w", err)
	}
	tenant, err := switchStatus(ctx, s.guard, in.TenantID, model.TenantActive)
	if err != nil {
		return nil, fmt.Errorf("reactivate tenant: %w", err)
	}
	s.activities.Record(ctx, model.Activity{ActorID: actorID, Action: model.ActionTenantReactivate,
		TargetID: tenant.ID, TenantID: tenant.ID})
	return &output.TenantReactivator{Tenant: *tenant}, nil
}
