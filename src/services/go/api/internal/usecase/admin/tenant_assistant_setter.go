package admin

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
)

// TenantAssistantSetter switches the AI assistant of a tenant on or off.
type TenantAssistantSetter interface {
	SetTenantAssistant(ctx context.Context, in input.TenantAssistantSetter) (*output.TenantAssistantSetter, error)
}
