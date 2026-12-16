package admin

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
)

// MemberRemover removes a user from a tenant.
type MemberRemover interface {
	RemoveMember(ctx context.Context, in input.MemberRemover) error
}
