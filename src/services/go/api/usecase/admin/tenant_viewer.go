package admin

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/usecase/admin/output"
)

// TenantViewer returns one tenant that is not deleted.
type TenantViewer interface {
	GetTenant(ctx context.Context, in input.TenantViewer) (*output.TenantViewer, error)
}
