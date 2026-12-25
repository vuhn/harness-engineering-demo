package helper_test

import (
	"context"
	"errors"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	gatewaymocks "github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/service/helper"
	helpermocks "github.com/vuhn/harness-engineering-demo/api/internal/usecase/helper/mocks"
)

// A mock without an expectation fails the test when it is called, so every
// refusal below also shows what is no longer read.
func TestTenantPermissionAuthorizer(t *testing.T) {
	type authorizeMocks struct {
		callers *helpermocks.MockCallerIdentifier
		tenants *gatewaymocks.MockTenantRepository
		access  *gatewaymocks.MockAccessChecker
	}
	type authorizeCase struct {
		permission model.Permission
		setup      func(m authorizeMocks)
		wantID     string
		wantErr    error
	}
	const (
		edit = model.Permission("tenant.member.edit")
		view = model.PermissionTenantProfileView
	)
	boom := errors.New("boom")
	acme := &model.Tenant{ID: "t1", Status: model.TenantActive}
	object := model.Object{Type: model.ObjectTenant, ID: "t1"}

	tests := map[string]authorizeCase{
		"allowed": {permission: edit, wantID: "u1", setup: func(m authorizeMocks) {
			gomock.InOrder(
				m.callers.EXPECT().Identify(gomock.Any(), "tok").Return("u1", nil),
				m.tenants.EXPECT().FindTenant(gomock.Any(), "T1").Return(acme, nil),
				m.access.EXPECT().Check(gomock.Any(), "u1", edit, object).Return(true, nil),
			)
		}},
		"an unknown caller reads no tenant": {permission: edit, wantErr: apperror.ErrUnauthenticated, setup: func(m authorizeMocks) {
			m.callers.EXPECT().Identify(gomock.Any(), "tok").Return("", apperror.ErrUnauthenticated)
		}},
		"an unknown or deleted tenant is not checked": {permission: edit, wantErr: apperror.ErrNotFound, setup: func(m authorizeMocks) {
			m.callers.EXPECT().Identify(gomock.Any(), "tok").Return("u1", nil)
			m.tenants.EXPECT().FindTenant(gomock.Any(), "T1").Return(nil, nil)
		}},
		"a suspended tenant is not checked": {permission: edit, wantErr: apperror.ErrNotFound, setup: func(m authorizeMocks) {
			m.callers.EXPECT().Identify(gomock.Any(), "tok").Return("u1", nil)
			m.tenants.EXPECT().FindTenant(gomock.Any(), "T1").Return(&model.Tenant{ID: "t1", Status: model.TenantSuspended}, nil)
		}},
		"the tenant store is down": {permission: edit, wantErr: apperror.ErrUnavailable, setup: func(m authorizeMocks) {
			m.callers.EXPECT().Identify(gomock.Any(), "tok").Return("u1", nil)
			m.tenants.EXPECT().FindTenant(gomock.Any(), "T1").Return(nil, boom)
		}},
		"refused, but may view the tenant": {permission: edit, wantErr: apperror.ErrPermissionDenied, setup: func(m authorizeMocks) {
			gomock.InOrder(
				m.callers.EXPECT().Identify(gomock.Any(), "tok").Return("u1", nil),
				m.tenants.EXPECT().FindTenant(gomock.Any(), "T1").Return(acme, nil),
				m.access.EXPECT().Check(gomock.Any(), "u1", edit, object).Return(false, nil),
				m.access.EXPECT().Check(gomock.Any(), "u1", view, object).Return(true, nil),
			)
		}},
		"refused, and may not view the tenant": {permission: edit, wantErr: apperror.ErrNotFound, setup: func(m authorizeMocks) {
			m.callers.EXPECT().Identify(gomock.Any(), "tok").Return("u1", nil)
			m.tenants.EXPECT().FindTenant(gomock.Any(), "T1").Return(acme, nil)
			m.access.EXPECT().Check(gomock.Any(), "u1", edit, object).Return(false, nil)
			m.access.EXPECT().Check(gomock.Any(), "u1", view, object).Return(false, nil)
		}},
		"refused the view itself is checked once": {permission: view, wantErr: apperror.ErrNotFound, setup: func(m authorizeMocks) {
			m.callers.EXPECT().Identify(gomock.Any(), "tok").Return("u1", nil)
			m.tenants.EXPECT().FindTenant(gomock.Any(), "T1").Return(acme, nil)
			m.access.EXPECT().Check(gomock.Any(), "u1", view, object).Return(false, nil)
		}},
		"the check fails closed, even with a yes": {permission: edit, wantErr: apperror.ErrUnavailable, setup: func(m authorizeMocks) {
			m.callers.EXPECT().Identify(gomock.Any(), "tok").Return("u1", nil)
			m.tenants.EXPECT().FindTenant(gomock.Any(), "T1").Return(acme, nil)
			m.access.EXPECT().Check(gomock.Any(), "u1", edit, object).Return(true, boom)
		}},
		"the check of the view fails": {permission: edit, wantErr: apperror.ErrUnavailable, setup: func(m authorizeMocks) {
			m.callers.EXPECT().Identify(gomock.Any(), "tok").Return("u1", nil)
			m.tenants.EXPECT().FindTenant(gomock.Any(), "T1").Return(acme, nil)
			m.access.EXPECT().Check(gomock.Any(), "u1", edit, object).Return(false, nil)
			m.access.EXPECT().Check(gomock.Any(), "u1", view, object).Return(true, boom)
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := authorizeMocks{
				callers: helpermocks.NewMockCallerIdentifier(ctrl),
				tenants: gatewaymocks.NewMockTenantRepository(ctrl),
				access:  gatewaymocks.NewMockAccessChecker(ctrl),
			}
			tc.setup(m)

			// asked for as T1, checked as the stored t1
			id, err := helper.NewTenantPermissionAuthorizer(m.callers, m.tenants, m.access).
				AuthorizeTenant(context.Background(), "tok", "T1", tc.permission)

			if id != tc.wantID || !errors.Is(err, tc.wantErr) {
				t.Errorf("AuthorizeTenant = %q, %v, want %q, %v", id, err, tc.wantID, tc.wantErr)
			}
		})
	}
}
