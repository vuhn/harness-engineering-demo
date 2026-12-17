package admin

import (
	"context"
	"fmt"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/service/helper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
)

func toMember(m model.Member) output.Member {
	return output.Member{
		UserID:      m.UserID,
		Username:    m.Username,
		DisplayName: m.DisplayName,
		UserStatus:  string(m.UserStatus),
		Role:        string(m.Role),
	}
}

// memberTuples are both tuples a membership can have in a tenant.
func memberTuples(tenantID, userID string) []model.AccessTuple {
	object := model.Object{Type: model.ObjectTenant, ID: tenantID}
	return []model.AccessTuple{
		{UserID: userID, Relation: model.RelationTenantAdmin, Object: object},
		{UserID: userID, Relation: model.RelationMember, Object: object},
	}
}

// roleChange writes the tuple of the membership and removes the other one, which
// also repairs what a failed commit left.
func roleChange(m model.Membership) (*model.AccessChange, error) {
	wanted, err := helper.MembershipTuple(m)
	if err != nil {
		return nil, err
	}
	change := &model.AccessChange{Writes: []model.AccessTuple{*wanted}}
	for _, tuple := range memberTuples(m.TenantID, m.UserID) {
		if tuple != *wanted {
			change.Deletes = append(change.Deletes, tuple)
		}
	}
	return change, nil
}

// keepsAdmin refuses a change that takes the role tenant_admin from the last
// active one. The tenant must be locked, so that two such changes take turns.
// role is what the member will hold; empty when they are removed.
func keepsAdmin(ctx context.Context, members gateway.MembershipStore, tenantID string, member model.Member,
	role model.Role) error {
	if member.Role != model.RoleTenantAdmin || role == model.RoleTenantAdmin || member.UserStatus != model.UserActive {
		return nil
	}
	admins, err := members.CountActiveAdmins(ctx, tenantID)
	if err != nil {
		return apperror.ErrUnavailable.WithCause(fmt.Errorf("count active admins: %w", err))
	}
	if admins <= 1 {
		return apperror.ErrLastTenantAdmin
	}
	return nil
}
