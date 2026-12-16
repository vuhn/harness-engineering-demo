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

// TenantRenamerService implements admin.TenantRenamer.
type TenantRenamerService struct {
	authorizer usecasehelper.Authorizer
	tenants    gateway.TenantRepository
	activities gateway.ActivityRecorder
}

var _ admin.TenantRenamer = (*TenantRenamerService)(nil)

// NewTenantRenamerService builds the service.
func NewTenantRenamerService(authorizer usecasehelper.Authorizer, tenants gateway.TenantRepository,
	activities gateway.ActivityRecorder) *TenantRenamerService {
	return &TenantRenamerService{authorizer: authorizer, tenants: tenants, activities: activities}
}

// RenameTenant implements admin.TenantRenamer. A name grants no access, so it
// takes no lock and writes no tuple.
func (s *TenantRenamerService) RenameTenant(ctx context.Context, in input.TenantRenamer) (*output.TenantRenamer, error) {
	actorID, err := s.authorizer.Authorize(ctx, in.Token, model.PermissionPlatformTenantEdit, model.PlatformObject)
	if err != nil {
		return nil, fmt.Errorf("rename tenant: %w", err)
	}
	tenant, err := s.tenants.RenameTenant(ctx, in.TenantID, in.Name)
	if err != nil {
		return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("rename tenant: %w", err))
	}
	if tenant == nil {
		return nil, apperror.ErrNotFound
	}
	s.activities.Record(ctx, model.Activity{ActorID: actorID, Action: model.ActionTenantEdit,
		TargetID: tenant.ID, TenantID: tenant.ID})
	tenant, counts, err := countedTenant(ctx, s.tenants, *tenant)
	if err != nil {
		return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("rename tenant: %w", err))
	}
	return &output.TenantRenamer{Tenant: toTenant(*tenant, *counts)}, nil
}
