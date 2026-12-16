package gateway

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
)

// MembershipRepository reads the members of tenants. A failure is returned as
// the store gave it.
type MembershipRepository interface {
	// ListMembers returns the members of the tenant after the cursor, ordered by
	// username ignoring case.
	ListMembers(ctx context.Context, params model.ListMembersParams) ([]model.Member, error)
}

// MembershipStore is the memberships as one unit of work reads and changes them.
type MembershipStore interface {
	MembershipRepository
	// FindMember returns the member. Not a member is nil with no error.
	FindMember(ctx context.Context, key model.MembershipKey) (*model.Member, error)
	// CountActiveAdmins counts the active users who are tenant_admin of the tenant.
	CountActiveAdmins(ctx context.Context, tenantID string) (int, error)
	// AddMember adds the membership. It reports false, and writes nothing, when
	// the user is a member already.
	AddMember(ctx context.Context, membership model.Membership) (bool, error)
	// SetRole gives the member a built-in role, which drops a custom one.
	SetRole(ctx context.Context, membership model.Membership) error
	// RemoveMember removes the membership.
	RemoveMember(ctx context.Context, key model.MembershipKey) error
}
