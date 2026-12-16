package admin

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
)

// MemberRoleChanger changes the role of a member.
type MemberRoleChanger interface {
	ChangeMemberRole(ctx context.Context, in input.MemberRoleChanger) (*output.MemberRoleChanger, error)
}
