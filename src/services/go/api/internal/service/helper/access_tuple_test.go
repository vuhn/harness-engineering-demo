package helper_test

import (
	"slices"
	"testing"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/service/helper"
)

func TestAccessTuples(t *testing.T) {
	acme := model.Object{Type: model.ObjectTenant, ID: "acme"}
	active := model.AccessTuple{EveryUser: true, Relation: model.RelationActive, Object: acme}
	assistant := model.AccessTuple{EveryUser: true, Relation: model.RelationAssistantOn, Object: acme}
	held := func(relation model.Relation) []model.AccessTuple {
		return []model.AccessTuple{{UserID: "u1", Relation: relation, Object: acme}}
	}
	membership := func(role model.Role) func() ([]model.AccessTuple, error) {
		return func() ([]model.AccessTuple, error) {
			tuple, err := helper.MembershipTuple(model.Membership{TenantID: "acme", UserID: "u1", Role: role})
			if err != nil {
				return nil, err
			}
			return []model.AccessTuple{*tuple}, nil
		}
	}
	tenant := func(status model.TenantStatus, on bool) func() ([]model.AccessTuple, error) {
		return func() ([]model.AccessTuple, error) {
			return helper.TenantTuples(model.TenantAccess{TenantID: "acme", Status: status, AssistantOn: on}), nil
		}
	}

	item := func(i model.ItemAccess) func() ([]model.AccessTuple, error) {
		return func() ([]model.AccessTuple, error) { return helper.ItemTuples(i), nil }
	}
	folder, document := model.Object{Type: model.ObjectFolder, ID: "f1"}, model.Object{Type: model.ObjectDocument, ID: "d1"}

	type tupleCase struct {
		tuples  func() ([]model.AccessTuple, error)
		want    []model.AccessTuple
		wantErr bool
	}
	tests := map[string]tupleCase{
		"a top-level folder has no parent": {
			tuples: item(model.ItemAccess{TenantID: "acme", ID: "f1", Kind: model.ItemFolder, OwnerID: "u1"}),
			want: []model.AccessTuple{{Subject: acme, Relation: model.RelationTenant, Object: folder},
				{UserID: "u1", Relation: model.RelationOwner, Object: folder}},
		},
		"a document in a folder": {
			tuples: item(model.ItemAccess{TenantID: "acme", ID: "d1", Kind: model.ItemDocument, ParentID: "f1", OwnerID: "u1"}),
			want: []model.AccessTuple{{Subject: acme, Relation: model.RelationTenant, Object: document},
				{Subject: folder, Relation: model.RelationParent, Object: document},
				{UserID: "u1", Relation: model.RelationOwner, Object: document}},
		},
		"platform admin": {
			tuples: func() ([]model.AccessTuple, error) {
				return []model.AccessTuple{helper.PlatformAdminTuple("u1")}, nil
			},
			want: []model.AccessTuple{{UserID: "u1", Relation: model.RelationPlatformAdmin, Object: model.Object{Type: model.ObjectPlatform, ID: "main"}}},
		},
		"active tenant":               {tuples: tenant(model.TenantActive, false), want: []model.AccessTuple{active}},
		"active tenant, assistant on": {tuples: tenant(model.TenantActive, true), want: []model.AccessTuple{active, assistant}},
		"suspended tenant":            {tuples: tenant(model.TenantSuspended, false)},
		"suspended tenant, switch on": {tuples: tenant(model.TenantSuspended, true), want: []model.AccessTuple{assistant}},
		"deleted tenant":              {tuples: tenant(model.TenantDeleted, false)},
		"tenant of an unknown status": {tuples: tenant("archived", false)},
		"tenant admin":                {tuples: membership(model.RoleTenantAdmin), want: held(model.RelationTenantAdmin)},
		"member":                      {tuples: membership(model.RoleMember), want: held(model.RelationMember)},
		"custom role":                 {tuples: membership(model.RoleCustom), want: held(model.RelationMember)},
		"unknown role grants nothing": {tuples: membership("owner"), wantErr: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := tc.tuples()
			if (err != nil) != tc.wantErr || !slices.Equal(got, tc.want) {
				t.Errorf("tuples = %v, %v, want %v", got, err, tc.want)
			}
		})
	}
}
