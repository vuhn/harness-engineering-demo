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
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
)

const tenantID = "t1"

var (
	tenantLocks  = model.Locks{Access: model.AccessLockShared, TenantID: tenantID}
	tenantObject = model.Object{Type: model.ObjectTenant, ID: tenantID}
	counts       = map[string]model.MemberCounts{tenantID: {Admins: 1, Members: 3}}
)

// acme is a tenant of the status, new for each call since a service may change it.
func acme(status model.TenantStatus) *model.Tenant {
	return &model.Tenant{ID: tenantID, Name: "Acme", Status: status}
}

func activity(action model.Action) model.Activity {
	return model.Activity{ActorID: "actor", Action: action, TargetID: tenantID, TenantID: tenantID}
}

// refuse answers the permission check with a refusal.
func (m *writeMocks) refuse(permission model.Permission) {
	m.authorizer.EXPECT().Authorize(gomock.Any(), "token", permission, model.PlatformObject).
		Return("", apperror.ErrPermissionDenied)
}

// changeCase is one call of a service that changes a tenant.
type changeCase struct {
	setup    func(m *writeMocks)
	wantName string
	wantSent *model.AccessChange
	wantErr  error
}

func runChanges(t *testing.T, tests map[string]changeCase, call func(m *writeMocks) (string, error)) {
	t.Helper()
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			m := newWriteMocks(gomock.NewController(t))
			tc.setup(m)

			got, err := call(m)

			if !errors.Is(err, tc.wantErr) || got != tc.wantName {
				t.Errorf("call = %q, %v, want %q, %v", got, err, tc.wantName, tc.wantErr)
			}
			if diff := cmp.Diff(tc.wantSent, m.sent); diff != "" {
				t.Errorf("tuples (-want +got):\n%s", diff)
			}
		})
	}
}

func TestRenameTenant(t *testing.T) {
	const key = model.PermissionPlatformTenantEdit
	down := errors.New("down")
	tests := map[string]changeCase{
		"renamed": {wantName: "New", setup: func(m *writeMocks) {
			m.allow(key)
			m.tenants.EXPECT().RenameTenant(gomock.Any(), tenantID, "New").
				Return(&model.Tenant{ID: tenantID, Name: "New"}, nil)
			m.activities.EXPECT().Record(gomock.Any(), activity(model.ActionTenantEdit))
			m.tenants.EXPECT().CountMembers(gomock.Any(), []string{tenantID}).Return(counts, nil)
		}},
		"refused": {wantErr: apperror.ErrPermissionDenied, setup: func(m *writeMocks) { m.refuse(key) }},
		"unknown or deleted": {wantErr: apperror.ErrNotFound, setup: func(m *writeMocks) {
			m.allow(key)
			m.tenants.EXPECT().RenameTenant(gomock.Any(), tenantID, "New").Return(nil, nil)
		}},
		"the store fails": {wantErr: apperror.ErrUnavailable, setup: func(m *writeMocks) {
			m.allow(key)
			m.tenants.EXPECT().RenameTenant(gomock.Any(), tenantID, "New").Return(nil, down)
		}},
	}
	runChanges(t, tests, func(m *writeMocks) (string, error) {
		out, err := admin.NewTenantRenamerService(m.authorizer, m.tenants, m.activities).
			RenameTenant(context.Background(), input.TenantRenamer{Token: "token", TenantID: tenantID, Name: "New"})
		if out == nil {
			return "", err
		}
		return out.Name, err
	})
}

func TestSetTenantAssistant(t *testing.T) {
	type assistantCase struct {
		enabled bool
		changeCase
	}
	const key = model.PermissionPlatformTenantAssistantEdit
	tuple := []model.AccessTuple{{EveryUser: true, Relation: model.RelationAssistantOn, Object: tenantObject}}
	found := func(enabled bool) func(m *writeMocks) {
		return func(m *writeMocks) {
			m.allow(key)
			m.write(tenantLocks)
			m.tenants.EXPECT().FindTenant(gomock.Any(), tenantID).Return(acme(model.TenantSuspended), nil)
			m.tenants.EXPECT().SetAssistant(gomock.Any(),
				model.SetAssistantParams{TenantID: tenantID, Enabled: enabled, ActorID: "actor"}).Return(nil)
			m.tenants.EXPECT().CountMembers(gomock.Any(), []string{tenantID}).Return(counts, nil)
			m.activities.EXPECT().Record(gomock.Any(), activity(model.ActionTenantAssistantEdit))
		}
	}
	tests := map[string]assistantCase{
		"on": {enabled: true, changeCase: changeCase{wantName: "Acme", setup: found(true),
			wantSent: &model.AccessChange{Writes: tuple}}},
		"off, also on a suspended tenant": {changeCase: changeCase{wantName: "Acme", setup: found(false),
			wantSent: &model.AccessChange{Deletes: tuple}}},
		"refused": {changeCase: changeCase{wantErr: apperror.ErrPermissionDenied,
			setup: func(m *writeMocks) { m.refuse(key) }}},
		"unknown or deleted": {changeCase: changeCase{wantErr: apperror.ErrNotFound, setup: func(m *writeMocks) {
			m.allow(key)
			m.write(tenantLocks)
			m.tenants.EXPECT().FindTenant(gomock.Any(), tenantID).Return(nil, nil)
		}}},
	}
	for name, tc := range tests {
		runChanges(t, map[string]changeCase{name: tc.changeCase}, func(m *writeMocks) (string, error) {
			out, err := admin.NewTenantAssistantSetterService(m.authorizer, m.guard, m.activities).
				SetTenantAssistant(context.Background(),
					input.TenantAssistantSetter{Token: "token", TenantID: tenantID, Enabled: tc.enabled})
			if out == nil {
				return "", err
			}
			return out.Name, err
		})
	}
}

// switched is a suspend or reactivate that goes through.
func switched(key model.Permission, action model.Action, from, to model.TenantStatus) func(m *writeMocks) {
	return func(m *writeMocks) {
		m.allow(key)
		m.write(tenantLocks)
		m.tenants.EXPECT().FindTenant(gomock.Any(), tenantID).Return(acme(from), nil)
		m.tenants.EXPECT().SetStatus(gomock.Any(), tenantID, to).Return(nil)
		m.tenants.EXPECT().CountMembers(gomock.Any(), []string{tenantID}).Return(counts, nil)
		m.activities.EXPECT().Record(gomock.Any(), activity(action))
	}
}

// missing is a change of a tenant that is unknown or deleted.
func missing(key model.Permission) func(m *writeMocks) {
	return func(m *writeMocks) {
		m.allow(key)
		m.write(tenantLocks)
		m.tenants.EXPECT().FindTenant(gomock.Any(), tenantID).Return(nil, nil)
	}
}

var activeTuples = []model.AccessTuple{{EveryUser: true, Relation: model.RelationActive, Object: tenantObject}}

func TestSuspendTenant(t *testing.T) {
	const key = model.PermissionPlatformTenantSuspend
	sent := &model.AccessChange{Deletes: activeTuples}
	tests := map[string]changeCase{
		"suspended": {wantName: "suspended", wantSent: sent,
			setup: switched(key, model.ActionTenantSuspend, model.TenantActive, model.TenantSuspended)},
		"again, sending the delete again": {wantName: "suspended", wantSent: sent,
			setup: switched(key, model.ActionTenantSuspend, model.TenantSuspended, model.TenantSuspended)},
		"refused":            {wantErr: apperror.ErrPermissionDenied, setup: func(m *writeMocks) { m.refuse(key) }},
		"unknown or deleted": {wantErr: apperror.ErrNotFound, setup: missing(key)},
	}
	runChanges(t, tests, func(m *writeMocks) (string, error) {
		out, err := admin.NewTenantSuspenderService(m.authorizer, m.guard, m.activities).
			SuspendTenant(context.Background(), input.TenantSuspender{Token: "token", TenantID: tenantID})
		if out == nil {
			return "", err
		}
		return out.Status, err
	})
}

func TestReactivateTenant(t *testing.T) {
	const key = model.PermissionPlatformTenantReactivate
	sent := &model.AccessChange{Writes: activeTuples}
	tests := map[string]changeCase{
		"reactivated": {wantName: "active", wantSent: sent,
			setup: switched(key, model.ActionTenantReactivate, model.TenantSuspended, model.TenantActive)},
		"again, sending the write again": {wantName: "active", wantSent: sent,
			setup: switched(key, model.ActionTenantReactivate, model.TenantActive, model.TenantActive)},
		"refused":            {wantErr: apperror.ErrPermissionDenied, setup: func(m *writeMocks) { m.refuse(key) }},
		"unknown or deleted": {wantErr: apperror.ErrNotFound, setup: missing(key)},
	}
	runChanges(t, tests, func(m *writeMocks) (string, error) {
		out, err := admin.NewTenantReactivatorService(m.authorizer, m.guard, m.activities).
			ReactivateTenant(context.Background(), input.TenantReactivator{Token: "token", TenantID: tenantID})
		if out == nil {
			return "", err
		}
		return out.Status, err
	})
}

func TestDeleteTenant(t *testing.T) {
	type deleteCase struct {
		confirm string
		changeCase
	}
	const key = model.PermissionPlatformTenantDelete
	found := func(m *writeMocks) {
		m.allow(key)
		m.write(tenantLocks)
		m.tenants.EXPECT().FindTenant(gomock.Any(), tenantID).Return(acme(model.TenantActive), nil)
	}
	tests := map[string]deleteCase{
		"deleted": {confirm: "Acme", changeCase: changeCase{wantSent: &model.AccessChange{Deletes: activeTuples},
			setup: func(m *writeMocks) {
				found(m)
				m.tenants.EXPECT().SetStatus(gomock.Any(), tenantID, model.TenantDeleted).Return(nil)
				m.activities.EXPECT().Record(gomock.Any(), activity(model.ActionTenantDelete))
			}}},
		"a name in other case": {confirm: "acme", changeCase: changeCase{wantErr: apperror.ErrInvalidInput, setup: found}},
		"a name with a space":  {confirm: "Acme ", changeCase: changeCase{wantErr: apperror.ErrInvalidInput, setup: found}},
		"refused": {confirm: "Acme", changeCase: changeCase{wantErr: apperror.ErrPermissionDenied,
			setup: func(m *writeMocks) { m.refuse(key) }}},
		"unknown or deleted": {confirm: "Acme", changeCase: changeCase{wantErr: apperror.ErrNotFound, setup: missing(key)}},
	}
	for name, tc := range tests {
		runChanges(t, map[string]changeCase{name: tc.changeCase}, func(m *writeMocks) (string, error) {
			return "", admin.NewTenantDeleterService(m.authorizer, m.guard, m.activities).DeleteTenant(context.Background(),
				input.TenantDeleter{Token: "token", TenantID: tenantID, ConfirmName: tc.confirm})
		})
	}
}
