package helper

import (
	"context"
	"fmt"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	usecasehelper "github.com/vuhn/harness-engineering-demo/api/internal/usecase/helper"
)

// TenantPermissionAuthorizer implements usecase/helper.TenantAuthorizer: the
// caller, then the status of the tenant, then the permission, and for a refusal
// whether the caller may view the tenant.
type TenantPermissionAuthorizer struct {
	callers usecasehelper.CallerIdentifier
	tenants gateway.TenantRepository
	access  gateway.AccessChecker
}

var _ usecasehelper.TenantAuthorizer = (*TenantPermissionAuthorizer)(nil)

// NewTenantPermissionAuthorizer builds the authorizer.
func NewTenantPermissionAuthorizer(callers usecasehelper.CallerIdentifier, tenants gateway.TenantRepository,
	access gateway.AccessChecker) *TenantPermissionAuthorizer {
	return &TenantPermissionAuthorizer{callers: callers, tenants: tenants, access: access}
}

// AuthorizeTenant implements usecase/helper.TenantAuthorizer. Only one line
// allows: every other way out is an error.
func (a *TenantPermissionAuthorizer) AuthorizeTenant(ctx context.Context, token, tenantID string,
	permission model.Permission) (string, error) {
	callerID, err := a.callers.Identify(ctx, token)
	if err != nil {
		return "", err
	}
	// read on every request, so that suspending takes effect at once
	tenant, err := a.tenants.FindTenant(ctx, tenantID)
	if err != nil {
		return "", apperror.ErrUnavailable.WithCause(fmt.Errorf("authorize in tenant: find tenant: %w", err))
	}
	if tenant == nil || tenant.Status != model.TenantActive {
		return "", apperror.ErrNotFound
	}
	// the stored ID, not the one asked for: OpenFGA compares IDs as text
	object := model.Object{Type: model.ObjectTenant, ID: tenant.ID}
	allowed, err := a.access.Check(ctx, callerID, permission, object)
	if err != nil {
		return "", apperror.ErrUnavailable.WithCause(fmt.Errorf("authorize in tenant: check permission: %w", err))
	}
	if allowed {
		return callerID, nil
	}
	if permission == model.PermissionTenantProfileView {
		return "", apperror.ErrNotFound
	}
	visible, err := a.access.Check(ctx, callerID, model.PermissionTenantProfileView, object)
	if err != nil {
		return "", apperror.ErrUnavailable.WithCause(fmt.Errorf("authorize in tenant: check view: %w", err))
	}
	if !visible {
		return "", apperror.ErrNotFound
	}
	return "", apperror.ErrPermissionDenied
}
