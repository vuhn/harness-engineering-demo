package admin_test

import (
	"context"
	"errors"
	"strconv"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/service/admin"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
)

const targetID = "u1"

var (
	adminLocks    = model.Locks{Access: model.AccessLockShared, PlatformAdmins: true}
	platformTuple = model.AccessTuple{UserID: targetID, Relation: model.RelationPlatformAdmin, Object: model.PlatformObject}
)

// person is a user of the status, new for each call since a service may change it.
func person(status model.UserStatus, isAdmin bool) *model.User {
	return &model.User{ID: targetID, Username: "ann", Status: status, PlatformAdmin: isAdmin}
}

func userActivity(action model.Action) model.Activity {
	return model.Activity{ActorID: "actor", Action: action, TargetID: targetID}
}

// locked is a change of the platform admins up to the second check of the caller.
func (m *writeMocks) locked(permission model.Permission, answer error) {
	m.allow(permission)
	m.write(adminLocks)
	m.authorizer.EXPECT().Confirm(gomock.Any(), m.users, "actor", permission, model.PlatformObject).Return(answer)
}

// found is a change of the platform admins up to the user lookup.
func (m *writeMocks) found(permission model.Permission, user *model.User) {
	m.locked(permission, nil)
	m.users.EXPECT().FindUserProfile(gomock.Any(), targetID).Return(user, nil)
}

func TestGrantPlatformAdmin(t *testing.T) {
	const key = model.PermissionPlatformAdminGrant
	down := errors.New("down")
	granted := &model.AccessChange{Writes: []model.AccessTuple{platformTuple}}
	// the fake guard hands a store error back as it is; the real one makes it
	// ErrUnavailable
	tests := map[string]changeCase{
		"granted": {wantName: "ann true", wantSent: granted, setup: func(m *writeMocks) {
			m.found(key, person(model.UserActive, false))
			m.admins.EXPECT().Add(gomock.Any(), targetID).Return(nil)
			m.activities.EXPECT().Record(gomock.Any(), userActivity(model.ActionPlatformAdminGrant))
		}},
		"an admin already is sent the tuple again": {wantName: "ann true", wantSent: granted, setup: func(m *writeMocks) {
			m.found(key, person(model.UserActive, true))
			m.admins.EXPECT().Add(gomock.Any(), targetID).Return(nil)
			m.activities.EXPECT().Record(gomock.Any(), userActivity(model.ActionPlatformAdminGrant))
		}},
		"the right is lost while waiting": {wantErr: apperror.ErrPermissionDenied, setup: func(m *writeMocks) {
			m.locked(key, apperror.ErrPermissionDenied)
		}},
		"refused":      {wantErr: apperror.ErrPermissionDenied, setup: func(m *writeMocks) { m.refuse(key) }},
		"unknown user": {wantErr: apperror.ErrNotFound, setup: func(m *writeMocks) { m.found(key, nil) }},
		"deactivated": {wantErr: apperror.ErrUserDeactivated, setup: func(m *writeMocks) {
			m.found(key, person(model.UserDeactivated, false))
		}},
		"the store fails": {wantErr: down, setup: func(m *writeMocks) {
			m.found(key, person(model.UserActive, false))
			m.admins.EXPECT().Add(gomock.Any(), targetID).Return(down)
		}},
	}
	runChanges(t, tests, func(m *writeMocks) (string, error) {
		out, err := admin.NewPlatformAdminGranterService(m.authorizer, m.guard, m.activities).
			GrantPlatformAdmin(context.Background(), input.PlatformAdminGranter{Token: "token", UserID: targetID})
		if err != nil {
			return "", err
		}
		return userLine(out.Username, out.PlatformAdmin), nil
	})
}

// userLine is what a case wants of an answered user.
func userLine(name string, isAdmin bool) string { return name + " " + strconv.FormatBool(isAdmin) }

func TestRevokePlatformAdmin(t *testing.T) {
	const key = model.PermissionPlatformAdminRevoke
	down := errors.New("down")
	revoked := &model.AccessChange{Deletes: []model.AccessTuple{platformTuple}}
	done := func(m *writeMocks) {
		m.activities.EXPECT().Record(gomock.Any(), userActivity(model.ActionPlatformAdminRevoke))
	}
	tests := map[string]changeCase{
		"revoked": {wantName: "ann false", wantSent: revoked, setup: func(m *writeMocks) {
			m.found(key, person(model.UserActive, true))
			m.admins.EXPECT().CountActive(gomock.Any()).Return(2, nil)
			m.admins.EXPECT().Remove(gomock.Any(), targetID).Return(nil)
			done(m)
		}},
		"a deactivated admin is not counted on": {wantName: "ann false", wantSent: revoked, setup: func(m *writeMocks) {
			m.found(key, person(model.UserDeactivated, true))
			m.admins.EXPECT().Remove(gomock.Any(), targetID).Return(nil)
			done(m)
		}},
		"not an admin is sent the delete again": {wantName: "ann false", wantSent: revoked, setup: func(m *writeMocks) {
			m.found(key, person(model.UserActive, false))
			done(m)
		}},
		"the last active admin": {wantErr: apperror.ErrLastPlatformAdmin, setup: func(m *writeMocks) {
			m.found(key, person(model.UserActive, true))
			m.admins.EXPECT().CountActive(gomock.Any()).Return(1, nil)
		}},
		"the right is lost while waiting": {wantErr: apperror.ErrPermissionDenied, setup: func(m *writeMocks) {
			m.locked(key, apperror.ErrPermissionDenied)
		}},
		"refused":      {wantErr: apperror.ErrPermissionDenied, setup: func(m *writeMocks) { m.refuse(key) }},
		"unknown user": {wantErr: apperror.ErrNotFound, setup: func(m *writeMocks) { m.found(key, nil) }},
		"the count fails": {wantErr: down, setup: func(m *writeMocks) {
			m.found(key, person(model.UserActive, true))
			m.admins.EXPECT().CountActive(gomock.Any()).Return(0, down)
		}},
		"the store fails": {wantErr: down, setup: func(m *writeMocks) {
			m.found(key, person(model.UserActive, true))
			m.admins.EXPECT().CountActive(gomock.Any()).Return(2, nil)
			m.admins.EXPECT().Remove(gomock.Any(), targetID).Return(down)
		}},
	}
	runChanges(t, tests, func(m *writeMocks) (string, error) {
		out, err := admin.NewPlatformAdminRevokerService(m.authorizer, m.guard, m.activities).
			RevokePlatformAdmin(context.Background(), input.PlatformAdminRevoker{Token: "token", UserID: targetID})
		if err != nil {
			return "", err
		}
		return userLine(out.Username, out.PlatformAdmin), nil
	})
}

func TestDeactivateUser(t *testing.T) {
	const key = model.PermissionPlatformUserDeactivate
	down := errors.New("down")
	// set answers the status change with the user as it then is
	set := func(m *writeMocks, isAdmin bool) {
		m.users.EXPECT().SetUserStatus(gomock.Any(), targetID, model.UserDeactivated).
			Return(person(model.UserDeactivated, isAdmin), nil)
		m.activities.EXPECT().Record(gomock.Any(), userActivity(model.ActionUserDeactivate))
	}
	// no case sends a tuple
	tests := map[string]changeCase{
		"deactivated": {wantName: "ann false", setup: func(m *writeMocks) {
			m.found(key, person(model.UserActive, false))
			set(m, false)
		}},
		"an admin of two keeps the role": {wantName: "ann true", setup: func(m *writeMocks) {
			m.found(key, person(model.UserActive, true))
			m.admins.EXPECT().CountActive(gomock.Any()).Return(2, nil)
			set(m, true)
		}},
		"deactivated already": {wantName: "ann true", setup: func(m *writeMocks) {
			m.found(key, person(model.UserDeactivated, true))
			set(m, true)
		}},
		"the last active admin": {wantErr: apperror.ErrLastPlatformAdmin, setup: func(m *writeMocks) {
			m.found(key, person(model.UserActive, true))
			m.admins.EXPECT().CountActive(gomock.Any()).Return(1, nil)
		}},
		"the right is lost while waiting": {wantErr: apperror.ErrPermissionDenied, setup: func(m *writeMocks) {
			m.locked(key, apperror.ErrPermissionDenied)
		}},
		"refused":      {wantErr: apperror.ErrPermissionDenied, setup: func(m *writeMocks) { m.refuse(key) }},
		"unknown user": {wantErr: apperror.ErrNotFound, setup: func(m *writeMocks) { m.found(key, nil) }},
		"the store fails": {wantErr: down, setup: func(m *writeMocks) {
			m.found(key, person(model.UserActive, false))
			m.users.EXPECT().SetUserStatus(gomock.Any(), targetID, model.UserDeactivated).Return(nil, down)
		}},
	}
	runChanges(t, tests, func(m *writeMocks) (string, error) {
		out, err := admin.NewUserDeactivatorService(m.authorizer, m.guard, m.activities).
			DeactivateUser(context.Background(), input.UserDeactivator{Token: "token", UserID: targetID})
		if err != nil {
			return "", err
		}
		return userLine(out.Username, out.PlatformAdmin), nil
	})
}

func TestReactivateUser(t *testing.T) {
	const key = model.PermissionPlatformUserReactivate
	down := errors.New("down")
	// no case sends a tuple
	tests := map[string]changeCase{
		"reactivated": {wantName: "ann true", setup: func(m *writeMocks) {
			m.locked(key, nil)
			m.users.EXPECT().SetUserStatus(gomock.Any(), targetID, model.UserActive).
				Return(person(model.UserActive, true), nil)
			m.activities.EXPECT().Record(gomock.Any(), userActivity(model.ActionUserReactivate))
		}},
		"the right is lost while waiting": {wantErr: apperror.ErrPermissionDenied, setup: func(m *writeMocks) {
			m.locked(key, apperror.ErrPermissionDenied)
		}},
		"refused": {wantErr: apperror.ErrPermissionDenied, setup: func(m *writeMocks) { m.refuse(key) }},
		"unknown user": {wantErr: apperror.ErrNotFound, setup: func(m *writeMocks) {
			m.locked(key, nil)
			m.users.EXPECT().SetUserStatus(gomock.Any(), targetID, model.UserActive).Return(nil, nil)
		}},
		"the store fails": {wantErr: down, setup: func(m *writeMocks) {
			m.locked(key, nil)
			m.users.EXPECT().SetUserStatus(gomock.Any(), targetID, model.UserActive).Return(nil, down)
		}},
	}
	runChanges(t, tests, func(m *writeMocks) (string, error) {
		out, err := admin.NewUserReactivatorService(m.authorizer, m.guard, m.activities).
			ReactivateUser(context.Background(), input.UserReactivator{Token: "token", UserID: targetID})
		if err != nil {
			return "", err
		}
		return userLine(out.Username, out.PlatformAdmin), nil
	})
}
