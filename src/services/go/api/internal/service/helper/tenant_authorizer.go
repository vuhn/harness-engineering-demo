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
// caller, then the status of the tenant, then the item when there is one, then
// the permission, and for a refusal whether the caller may view the object.
type TenantPermissionAuthorizer struct {
	callers usecasehelper.CallerIdentifier
	tenants gateway.TenantRepository
	items   gateway.ItemRepository
	access  gateway.AccessChecker
}

var _ usecasehelper.TenantAuthorizer = (*TenantPermissionAuthorizer)(nil)

// NewTenantPermissionAuthorizer builds the authorizer.
func NewTenantPermissionAuthorizer(callers usecasehelper.CallerIdentifier, tenants gateway.TenantRepository,
	items gateway.ItemRepository, access gateway.AccessChecker) *TenantPermissionAuthorizer {
	return &TenantPermissionAuthorizer{callers: callers, tenants: tenants, items: items, access: access}
}

// AuthorizeTenant implements usecase/helper.TenantAuthorizer.
func (a *TenantPermissionAuthorizer) AuthorizeTenant(ctx context.Context, token, tenantID string,
	permission model.Permission) (string, error) {
	callerID, tenant, err := a.enter(ctx, token, tenantID)
	if err != nil {
		return "", err
	}
	// the stored ID, not the one asked for: OpenFGA compares IDs as text
	object := model.Object{Type: model.ObjectTenant, ID: tenant.ID}
	if err := a.require(ctx, callerID, permission, model.PermissionTenantProfileView, object); err != nil {
		return "", err
	}
	return callerID, nil
}

// AuthorizeItem implements usecase/helper.TenantAuthorizer.
func (a *TenantPermissionAuthorizer) AuthorizeItem(ctx context.Context, token string, key model.ItemKey,
	permission model.Permission) (*model.AuthorizedItem, error) {
	callerID, _, err := a.enter(ctx, token, key.TenantID)
	if err != nil {
		return nil, err
	}
	item, err := a.items.FindItem(ctx, key)
	if err != nil {
		return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("authorize item: find item: %w", err))
	}
	if item == nil {
		return nil, apperror.ErrNotFound
	}
	if err := a.require(ctx, callerID, permission, ItemViewPermission(item.Kind), ItemObject(item.Kind, item.ID)); err != nil {
		return nil, err
	}
	return &model.AuthorizedItem{CallerID: callerID, Item: *item}, nil
}

// ItemViewPermission is the view key of an item of the kind.
func ItemViewPermission(kind model.ItemKind) model.Permission {
	if kind == model.ItemDocument {
		return model.PermissionTenantDocumentView
	}
	return model.PermissionTenantFolderView
}

// enter returns the caller and the tenant when the tenant is active.
func (a *TenantPermissionAuthorizer) enter(ctx context.Context, token, tenantID string) (string, *model.Tenant, error) {
	callerID, err := a.callers.Identify(ctx, token)
	if err != nil {
		return "", nil, err
	}
	// read on every request, so that suspending takes effect at once
	tenant, err := a.tenants.FindTenant(ctx, tenantID)
	if err != nil {
		return "", nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("authorize in tenant: find tenant: %w", err))
	}
	if tenant == nil || tenant.Status != model.TenantActive {
		return "", nil, apperror.ErrNotFound
	}
	return callerID, tenant, nil
}

// require returns nil only when the caller holds the permission on the object.
// Only one line allows: every other way out is an error. Who may not view the
// object either is told that there is none.
func (a *TenantPermissionAuthorizer) require(ctx context.Context, callerID string, permission, view model.Permission,
	object model.Object) error {
	allowed, err := a.access.Check(ctx, callerID, permission, object)
	if err != nil {
		return apperror.ErrUnavailable.WithCause(fmt.Errorf("authorize in tenant: check permission: %w", err))
	}
	if allowed {
		return nil
	}
	if permission == view {
		return apperror.ErrNotFound
	}
	visible, err := a.access.Check(ctx, callerID, view, object)
	if err != nil {
		return apperror.ErrUnavailable.WithCause(fmt.Errorf("authorize in tenant: check view: %w", err))
	}
	if !visible {
		return apperror.ErrNotFound
	}
	return apperror.ErrPermissionDenied
}
