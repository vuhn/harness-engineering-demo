package admin

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
)

// MemberAdder adds a user to a tenant.
type MemberAdder interface {
	AddMember(ctx context.Context, in input.MemberAdder) (*output.MemberAdder, error)
}
