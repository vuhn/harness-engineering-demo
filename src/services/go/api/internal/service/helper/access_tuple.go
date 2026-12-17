package helper

import (
	"fmt"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
)

// Which tuples a stored record implies. The operations that change records and
// the access load share these rules.

// PlatformAdminTuple is the tuple of a platform admin. A deactivated admin
// keeps it: the authorizer refuses them before any check.
func PlatformAdminTuple(userID string) model.AccessTuple {
	return model.AccessTuple{
		UserID:   userID,
		Relation: model.RelationPlatformAdmin,
		Object:   model.PlatformObject,
	}
}

// TenantTuples are the switches of a tenant that are on. A suspended or deleted
// tenant has no active tuple, which denies every tenant permission.
func TenantTuples(t model.TenantAccess) []model.AccessTuple {
	object := model.Object{Type: model.ObjectTenant, ID: t.TenantID}
	var tuples []model.AccessTuple
	if t.Status == model.TenantActive {
		tuples = append(tuples, model.AccessTuple{EveryUser: true, Relation: model.RelationActive, Object: object})
	}
	if t.AssistantOn {
		tuples = append(tuples, model.AccessTuple{EveryUser: true, Relation: model.RelationAssistantOn, Object: object})
	}
	return tuples
}

// MembershipTuple is the tuple of one membership. A custom role is a member
// until custom roles grant access of their own. An unknown role is an error.
func MembershipTuple(m model.Membership) (*model.AccessTuple, error) {
	tuple := model.AccessTuple{UserID: m.UserID, Object: model.Object{Type: model.ObjectTenant, ID: m.TenantID}}
	switch m.Role {
	case model.RoleTenantAdmin:
		tuple.Relation = model.RelationTenantAdmin
	case model.RoleMember, model.RoleCustom:
		tuple.Relation = model.RelationMember
	default:
		return nil, apperror.ErrInternal.WithCause(fmt.Errorf("membership of user %s: unknown role %q", m.UserID, m.Role))
	}
	return &tuple, nil
}
