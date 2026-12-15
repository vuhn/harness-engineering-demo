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

// TenantViewerService implements admin.TenantViewer.
type TenantViewerService struct {
	authorizer usecasehelper.Authorizer
	tenants    gateway.TenantRepository
}

var _ admin.TenantViewer = (*TenantViewerService)(nil)

// NewTenantViewerService builds the service.
func NewTenantViewerService(authorizer usecasehelper.Authorizer, tenants gateway.TenantRepository) *TenantViewerService {
	return &TenantViewerService{authorizer: authorizer, tenants: tenants}
}

// GetTenant implements admin.TenantViewer. The permission is checked before the
// tenant is looked up, so a refused caller learns nothing about it.
func (s *TenantViewerService) GetTenant(ctx context.Context, in input.TenantViewer) (*output.TenantViewer, error) {
	if _, err := s.authorizer.Authorize(ctx, in.Token, model.PermissionPlatformTenantView, model.PlatformObject); err != nil {
		return nil, fmt.Errorf("get tenant: %w", err)
	}
	tenant, err := s.tenants.FindTenant(ctx, in.TenantID)
	if err != nil {
		return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("get tenant: find: %w", err))
	}
	if tenant == nil {
		return nil, apperror.ErrNotFound
	}
	counts, err := s.tenants.CountMembers(ctx, []string{tenant.ID})
	if err != nil {
		return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("get tenant: count members: %w", err))
	}
	assistant, err := s.tenants.AssistantEnabled(ctx, tenant.ID)
	if err != nil {
		return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("get tenant: assistant switch: %w", err))
	}
	return &output.TenantViewer{Tenant: toTenant(*tenant, counts[tenant.ID]), AssistantEnabled: assistant}, nil
}
