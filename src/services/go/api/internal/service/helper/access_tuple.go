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

// ItemObject is the object the permissions of an item are checked on.
func ItemObject(kind model.ItemKind, id string) model.Object {
	if kind == model.ItemDocument {
		return model.Object{Type: model.ObjectDocument, ID: id}
	}
	return model.Object{Type: model.ObjectFolder, ID: id}
}

// ItemTuples tie an item to its tenant, to the folder it is in and to its owner.
// One at the top level has no parent: the hidden root is no object.
func ItemTuples(i model.ItemAccess) []model.AccessTuple {
	object := ItemObject(i.Kind, i.ID)
	tuples := []model.AccessTuple{{
		Subject:  model.Object{Type: model.ObjectTenant, ID: i.TenantID},
		Relation: model.RelationTenant, Object: object,
	}}
	if i.ParentID != "" {
		tuples = append(tuples, ParentTuple(object, i.ParentID))
	}
	return append(tuples, model.AccessTuple{UserID: i.OwnerID, Relation: model.RelationOwner, Object: object})
}

// ParentTuple puts an item into a folder.
func ParentTuple(item model.Object, folderID string) model.AccessTuple {
	return model.AccessTuple{Subject: ItemObject(model.ItemFolder, folderID), Relation: model.RelationParent, Object: item}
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
