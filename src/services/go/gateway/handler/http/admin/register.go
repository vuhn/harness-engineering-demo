// Package admin registers the routes of the platform admin, kept apart from the
// others (docs/harness/layer-structure.md "Separating an audience").
package admin

import (
	"context"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"

	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
)

// Register adds the /v1/platform routes of the api service's admin services. The
// api service checks the permission of every one; the gateway decides nothing.
func Register(ctx context.Context, routes *runtime.ServeMux, api *grpc.ClientConn) error {
	for _, register := range []func(context.Context, *runtime.ServeMux, *grpc.ClientConn) error{
		adminv1.RegisterTenantServiceHandler,
		adminv1.RegisterUserServiceHandler,
		adminv1.RegisterMembershipServiceHandler,
		adminv1.RegisterPlatformAdminServiceHandler,
	} {
		if err := register(ctx, routes, api); err != nil {
			return err
		}
	}
	return nil
}
