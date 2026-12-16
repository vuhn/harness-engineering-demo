package admin_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
	"go.uber.org/mock/gomock"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/service/admin"
	"github.com/vuhn/harness-engineering-demo/api/internal/service/helper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
)

const userID = "u9"

var (
	key         = model.MembershipKey{TenantID: tenantID, UserID: userID}
	adminTuple  = model.AccessTuple{UserID: userID, Relation: model.RelationTenantAdmin, Object: tenantObject}
	memberTuple = model.AccessTuple{UserID: userID, Relation: model.RelationMember, Object: tenantObject}
)

func member(role model.Role, status model.UserStatus) *model.Member {
	return &model.Member{UserID: userID, Username: "ann", Role: role, UserStatus: status}
}

func memberActivity(action model.Action) model.Activity {
	return model.Activity{ActorID: "actor", Action: action, TargetID: userID, TenantID: tenantID}
}

// inTenant is a member change up to its tenant lookup.
func inTenant(m *writeMocks, permission model.Permission) {
	m.allow(permission)
	m.write(tenantLocks)
	m.tenants.EXPECT().FindTenant(gomock.Any(), tenantID).Return(acme(model.TenantActive), nil)
}

func found(m *writeMocks, permission model.Permission, existing *model.Member) {
	inTenant(m, permission)
	m.members.EXPECT().FindMember(gomock.Any(), key).Return(existing, nil)
}

func TestAddMember(t *testing.T) {
	const permission = model.PermissionPlatformMembershipCreate
	membership := model.Membership{TenantID: tenantID, UserID: userID, Role: model.RoleMember}
	active := &model.User{ID: userID, Status: model.UserActive}
	tests := map[string]changeCase{
		"added": {wantName: "ann member",
			wantSent: &model.AccessChange{Writes: []model.AccessTuple{memberTuple}, Deletes: []model.AccessTuple{adminTuple}},
			setup: func(m *writeMocks) {
				inTenant(m, permission)
				m.users.EXPECT().FindUserByID(gomock.Any(), userID).Return(active, nil)
				m.members.EXPECT().AddMember(gomock.Any(), membership).Return(true, nil)
				m.members.EXPECT().FindMember(gomock.Any(), key).Return(member(model.RoleMember, model.UserActive), nil)
				m.activities.EXPECT().Record(gomock.Any(), memberActivity(model.ActionMembershipCreate))
			}},
		"already a member, nothing sent": {wantErr: apperror.ErrAlreadyExists, setup: func(m *writeMocks) {
			inTenant(m, permission)
			m.users.EXPECT().FindUserByID(gomock.Any(), userID).Return(active, nil)
			m.members.EXPECT().AddMember(gomock.Any(), membership).Return(false, nil)
		}},
		"deactivated user": {wantErr: apperror.ErrUserDeactivated, setup: func(m *writeMocks) {
			inTenant(m, permission)
			m.users.EXPECT().FindUserByID(gomock.Any(), userID).Return(&model.User{ID: userID, Status: model.UserDeactivated}, nil)
		}},
		"unknown user": {wantErr: apperror.ErrNotFound, setup: func(m *writeMocks) {
			inTenant(m, permission)
			m.users.EXPECT().FindUserByID(gomock.Any(), userID).Return(nil, nil)
		}},
		"refused":            {wantErr: apperror.ErrPermissionDenied, setup: func(m *writeMocks) { m.refuse(permission) }},
		"unknown or deleted": {wantErr: apperror.ErrNotFound, setup: missing(permission)},
	}
	runChanges(t, tests, func(m *writeMocks) (string, error) {
		out, err := admin.NewMemberAdderService(m.authorizer, m.guard, m.activities).AddMember(context.Background(),
			input.MemberAdder{Token: "token", TenantID: tenantID, UserID: userID, Role: "member"})
		if out == nil {
			return "", err
		}
		return out.Username + " " + out.Role, err
	})
}

func TestChangeMemberRole(t *testing.T) {
	type roleCase struct {
		role string
		changeCase
	}
	const permission = model.PermissionPlatformMembershipEdit
	to := func(role model.Role) model.Membership {
		return model.Membership{TenantID: tenantID, UserID: userID, Role: role}
	}
	demote := &model.AccessChange{Writes: []model.AccessTuple{memberTuple}, Deletes: []model.AccessTuple{adminTuple}}
	promote := &model.AccessChange{Writes: []model.AccessTuple{adminTuple}, Deletes: []model.AccessTuple{memberTuple}}
	changed := func(m *writeMocks, role model.Role) {
		m.members.EXPECT().SetRole(gomock.Any(), to(role)).Return(nil)
		m.activities.EXPECT().Record(gomock.Any(), memberActivity(model.ActionMembershipEdit))
	}
	admins := func(m *writeMocks, n int) {
		m.members.EXPECT().CountActiveAdmins(gomock.Any(), tenantID).Return(n, nil)
	}
	tests := map[string]roleCase{
		"demote one of two": {role: "member", changeCase: changeCase{wantName: "member", wantSent: demote, setup: func(m *writeMocks) {
			found(m, permission, member(model.RoleTenantAdmin, model.UserActive))
			admins(m, 2)
			changed(m, model.RoleMember)
		}}},
		"the last active admin": {role: "member", changeCase: changeCase{wantErr: apperror.ErrLastTenantAdmin, setup: func(m *writeMocks) {
			found(m, permission, member(model.RoleTenantAdmin, model.UserActive))
			admins(m, 1)
		}}},
		"a deactivated admin": {role: "member", changeCase: changeCase{wantName: "member", wantSent: demote, setup: func(m *writeMocks) {
			found(m, permission, member(model.RoleTenantAdmin, model.UserDeactivated))
			changed(m, model.RoleMember)
		}}},
		"a custom role": {role: "member", changeCase: changeCase{wantName: "member", wantSent: demote, setup: func(m *writeMocks) {
			found(m, permission, member(model.RoleCustom, model.UserActive))
			changed(m, model.RoleMember)
		}}},
		"the role held already": {role: "tenant_admin", changeCase: changeCase{wantName: "tenant_admin", wantSent: promote, setup: func(m *writeMocks) {
			found(m, permission, member(model.RoleTenantAdmin, model.UserActive))
			changed(m, model.RoleTenantAdmin)
		}}},
		"not a member": {role: "member", changeCase: changeCase{wantErr: apperror.ErrNotFound, setup: func(m *writeMocks) {
			found(m, permission, nil)
		}}},
		"refused": {role: "member", changeCase: changeCase{wantErr: apperror.ErrPermissionDenied,
			setup: func(m *writeMocks) { m.refuse(permission) }}},
		"unknown or deleted": {role: "member", changeCase: changeCase{wantErr: apperror.ErrNotFound, setup: missing(permission)}},
	}
	for name, tc := range tests {
		runChanges(t, map[string]changeCase{name: tc.changeCase}, func(m *writeMocks) (string, error) {
			out, err := admin.NewMemberRoleChangerService(m.authorizer, m.guard, m.activities).ChangeMemberRole(context.Background(),
				input.MemberRoleChanger{Token: "token", TenantID: tenantID, UserID: userID, Role: tc.role})
			if out == nil {
				return "", err
			}
			return out.Role, err
		})
	}
}

func TestRemoveMember(t *testing.T) {
	const permission = model.PermissionPlatformMembershipDelete
	both := &model.AccessChange{Deletes: []model.AccessTuple{adminTuple, memberTuple}}
	tests := map[string]changeCase{
		"removed": {wantSent: both, setup: func(m *writeMocks) {
			found(m, permission, member(model.RoleMember, model.UserActive))
			m.members.EXPECT().RemoveMember(gomock.Any(), key).Return(nil)
			m.activities.EXPECT().Record(gomock.Any(), memberActivity(model.ActionMembershipDelete))
		}},
		"the last active admin": {wantErr: apperror.ErrLastTenantAdmin, setup: func(m *writeMocks) {
			found(m, permission, member(model.RoleTenantAdmin, model.UserActive))
			m.members.EXPECT().CountActiveAdmins(gomock.Any(), tenantID).Return(1, nil)
		}},
		// the tuples still go, and nothing is recorded
		"not a member":       {wantSent: both, wantErr: apperror.ErrNotFound, setup: func(m *writeMocks) { found(m, permission, nil) }},
		"refused":            {wantErr: apperror.ErrPermissionDenied, setup: func(m *writeMocks) { m.refuse(permission) }},
		"unknown or deleted": {wantErr: apperror.ErrNotFound, setup: missing(permission)},
	}
	runChanges(t, tests, func(m *writeMocks) (string, error) {
		return "", admin.NewMemberRemoverService(m.authorizer, m.guard, m.activities).RemoveMember(context.Background(),
			input.MemberRemover{Token: "token", TenantID: tenantID, UserID: userID})
	})
}

func TestListTenantMembers(t *testing.T) {
	type listCase struct {
		in      input.MemberLister
		setup   func(m *writeMocks)
		want    *output.MemberLister
		wantErr error
	}
	const permission = model.PermissionPlatformTenantView
	in := input.MemberLister{Token: "token", TenantID: tenantID, PageSize: 1}
	two := []model.Member{{UserID: "u1", Username: "ann"}, {UserID: "u2", Username: "ben"}}
	foundTenant := func(m *writeMocks) {
		m.allow(permission)
		m.tenants.EXPECT().FindTenant(gomock.Any(), tenantID).Return(acme(model.TenantActive), nil)
	}
	tests := map[string]listCase{
		"a page with a next one": {in: in, want: &output.MemberLister{Members: []output.Member{{UserID: "u1", Username: "ann"}},
			NextPageToken: helper.EncodePageToken("ann", "u1")}, setup: func(m *writeMocks) {
			foundTenant(m)
			m.members.EXPECT().ListMembers(gomock.Any(), model.ListMembersParams{TenantID: tenantID, Limit: 2}).Return(two, nil)
		}},
		"a bad page token": {in: input.MemberLister{Token: "token", TenantID: tenantID, PageToken: "x"},
			wantErr: apperror.ErrInvalidInput, setup: func(m *writeMocks) { m.allow(permission) }},
		"refused": {in: in, wantErr: apperror.ErrPermissionDenied, setup: func(m *writeMocks) { m.refuse(permission) }},
		"unknown or deleted": {in: in, wantErr: apperror.ErrNotFound, setup: func(m *writeMocks) {
			m.allow(permission)
			m.tenants.EXPECT().FindTenant(gomock.Any(), tenantID).Return(nil, nil)
		}},
		"the store fails": {in: in, wantErr: apperror.ErrUnavailable, setup: func(m *writeMocks) {
			foundTenant(m)
			m.members.EXPECT().ListMembers(gomock.Any(), gomock.Any()).Return(nil, errors.New("down"))
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			m := newWriteMocks(gomock.NewController(t))
			tc.setup(m)

			got, err := admin.NewMemberListerService(m.authorizer, m.tenants, m.members).ListTenantMembers(context.Background(), tc.in)

			if !errors.Is(err, tc.wantErr) {
				t.Errorf("error = %v, want %v", err, tc.wantErr)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("output (-want +got):\n%s", diff)
			}
		})
	}
}
