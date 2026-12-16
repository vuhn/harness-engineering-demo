package admin

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
)

// MemberLister lists the members of a tenant.
type MemberLister interface {
	ListTenantMembers(ctx context.Context, in input.MemberLister) (*output.MemberLister, error)
}
