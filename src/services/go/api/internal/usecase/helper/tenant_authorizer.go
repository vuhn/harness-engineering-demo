package helper

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
)

// TenantAuthorizer is the Authorizer of the operations inside a tenant. It
// differs in two ways: it reads the status of the tenant, and it answers "not
// found" to a caller who may not know that the tenant exists.
type TenantAuthorizer interface {
	// AuthorizeTenant checks a permission whose object is the tenant. It returns
	// the ID of the caller when the token is of an active user, the tenant is
	// active and the user holds the permission on it. Otherwise it returns an
	// error: apperror.ErrUnauthenticated; ErrNotFound when there is no such
	// active tenant or the caller may not view it; ErrPermissionDenied when they
	// may view it; or ErrUnavailable when that could not be found out (fail
	// closed). The handler has checked that tenantID is a UUID.
	AuthorizeTenant(ctx context.Context, token, tenantID string, permission model.Permission) (string, error)
}
