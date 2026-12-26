package helper

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
)

// TenantAuthorizer is the Authorizer of the operations inside a tenant. It
// differs in two ways: it reads the status of the tenant, and it answers "not
// found" to a caller who may not know that the tenant or item exists.
type TenantAuthorizer interface {
	// AuthorizeTenant checks a permission whose object is the tenant. It returns
	// the ID of the caller when the token is of an active user, the tenant is
	// active and the user holds the permission on it. Otherwise it returns an
	// error: apperror.ErrUnauthenticated; ErrNotFound when there is no such
	// active tenant or the caller may not view it; ErrPermissionDenied when they
	// may view it; or ErrUnavailable when that could not be found out (fail
	// closed). The handler has checked that tenantID is a UUID.
	AuthorizeTenant(ctx context.Context, token, tenantID string, permission model.Permission) (string, error)
	// AuthorizeItem checks a permission whose object is a folder or document. It
	// returns the item and the ID of the caller under the same conditions, when
	// the item is in that tenant, is of that kind and is not deleted. The errors
	// are those of AuthorizeTenant, with ErrNotFound also for no such item and
	// for one the caller may not view. The handler has checked that both IDs are
	// UUIDs.
	AuthorizeItem(ctx context.Context, token string, key model.ItemKey, permission model.Permission) (*model.AuthorizedItem, error)
}
