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

// TenantSuspenderService implements admin.TenantSuspender.
type TenantSuspenderService struct {
	authorizer usecasehelper.Authorizer
	guard      usecasehelper.AccessWriteGuard
	activities gateway.ActivityRecorder
}

var _ admin.TenantSuspender = (*TenantSuspenderService)(nil)

// NewTenantSuspenderService builds the service.
func NewTenantSuspenderService(authorizer usecasehelper.Authorizer, guard usecasehelper.AccessWriteGuard,
	activities gateway.ActivityRecorder) *TenantSuspenderService {
	return &TenantSuspenderService{authorizer: authorizer, guard: guard, activities: activities}
}

// SuspendTenant implements admin.TenantSuspender.
func (s *TenantSuspenderService) SuspendTenant(ctx context.Context, in input.TenantSuspender) (*output.TenantSuspender, error) {
	actorID, err := s.authorizer.Authorize(ctx, in.Token, model.PermissionPlatformTenantSuspend, model.PlatformObject)
	if err != nil {
		return nil, fmt.Errorf("suspend tenant: %w", err)
	}
	tenant, err := switchStatus(ctx, s.guard, in.TenantID, model.TenantSuspended)
	if err != nil {
		return nil, fmt.Errorf("suspend tenant: %w", err)
	}
	s.activities.Record(ctx, model.Activity{ActorID: actorID, Action: model.ActionTenantSuspend,
		TargetID: tenant.ID, TenantID: tenant.ID})
	return &output.TenantSuspender{Tenant: *tenant}, nil
}
