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

// TenantAssistantSetterService implements admin.TenantAssistantSetter.
type TenantAssistantSetterService struct {
	authorizer usecasehelper.Authorizer
	guard      usecasehelper.AccessWriteGuard
	activities gateway.ActivityRecorder
}

var _ admin.TenantAssistantSetter = (*TenantAssistantSetterService)(nil)

// NewTenantAssistantSetterService builds the service.
func NewTenantAssistantSetterService(authorizer usecasehelper.Authorizer, guard usecasehelper.AccessWriteGuard,
	activities gateway.ActivityRecorder) *TenantAssistantSetterService {
	return &TenantAssistantSetterService{authorizer: authorizer, guard: guard, activities: activities}
}

// SetTenantAssistant implements admin.TenantAssistantSetter. The tuple is sent
// even when the switch does not change, which repairs what a failed commit left.
func (s *TenantAssistantSetterService) SetTenantAssistant(ctx context.Context, in input.TenantAssistantSetter) (*output.TenantAssistantSetter, error) {
	actorID, err := s.authorizer.Authorize(ctx, in.Token, model.PermissionPlatformTenantAssistantEdit, model.PlatformObject)
	if err != nil {
		return nil, err
	}
	var out *output.TenantAssistantSetter
	err = s.guard.Write(ctx, lockTenant(in.TenantID), func(ctx context.Context, repos gateway.Repositories) (*model.AccessChange, error) {
		tenant, err := findTenant(ctx, repos.Tenants, in.TenantID)
		if err != nil {
			return nil, err
		}
		if err := repos.Tenants.SetAssistant(ctx, model.SetAssistantParams{
			TenantID: tenant.ID, Enabled: in.Enabled, ActorID: actorID,
		}); err != nil {
			return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("set assistant switch: %w", err))
		}
		tenant, counts, err := countedTenant(ctx, repos.Tenants, *tenant)
		if err != nil {
			return nil, err
		}
		out = &output.TenantAssistantSetter{Tenant: toTenant(*tenant, *counts)}
		tuple := model.AccessTuple{EveryUser: true, Relation: model.RelationAssistantOn,
			Object: model.Object{Type: model.ObjectTenant, ID: tenant.ID}}
		if in.Enabled {
			return &model.AccessChange{Writes: []model.AccessTuple{tuple}}, nil
		}
		return &model.AccessChange{Deletes: []model.AccessTuple{tuple}}, nil
	})
	if err != nil {
		return nil, err
	}
	s.activities.Record(ctx, model.Activity{ActorID: actorID, Action: model.ActionTenantAssistantEdit,
		TargetID: in.TenantID, TenantID: in.TenantID})
	return out, nil
}
