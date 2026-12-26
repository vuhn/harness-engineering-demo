package helper_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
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
			id, err := helper.NewTenantPermissionAuthorizer(m.callers, m.tenants, nil, m.access).
				AuthorizeTenant(context.Background(), "tok", "T1", tc.permission)

			if id != tc.wantID || !errors.Is(err, tc.wantErr) {
				t.Errorf("AuthorizeTenant = %q, %v, want %q, %v", id, err, tc.wantID, tc.wantErr)
			}
		})
	}
}

func TestTenantPermissionAuthorizerOfItems(t *testing.T) {
	type authorizeMocks struct {
		callers *helpermocks.MockCallerIdentifier
		tenants *gatewaymocks.MockTenantRepository
		items   *gatewaymocks.MockItemRepository
		access  *gatewaymocks.MockAccessChecker
	}
	type authorizeCase struct {
		kind       model.ItemKind
		permission model.Permission
		setup      func(m authorizeMocks)
		want       *model.AuthorizedItem
		wantErr    error
	}
	const (
		edit         = model.Permission("tenant.folder.edit")
		view         = model.PermissionTenantFolderView
		documentEdit = model.Permission("tenant.document.edit")
		documentView = model.PermissionTenantDocumentView
	)
	boom := errors.New("boom")
	// asked for as T1 and F1, checked as the stored f1
	folderKey := model.ItemKey{TenantID: "T1", ID: "F1", Kind: model.ItemFolder}
	documentKey := model.ItemKey{TenantID: "T1", ID: "F1", Kind: model.ItemDocument}
	folder := model.Item{ID: "f1", TenantID: "t1", Kind: model.ItemFolder, Name: "Plans"}
	document := model.Item{ID: "d1", TenantID: "t1", Kind: model.ItemDocument}
	folderObject := model.Object{Type: model.ObjectFolder, ID: "f1"}
	documentObject := model.Object{Type: model.ObjectDocument, ID: "d1"}
	acme := &model.Tenant{ID: "t1", Status: model.TenantActive}

	tests := map[string]authorizeCase{
		"allowed": {kind: model.ItemFolder, permission: edit, want: &model.AuthorizedItem{CallerID: "u1", Item: folder}, setup: func(m authorizeMocks) {
			gomock.InOrder(
				m.callers.EXPECT().Identify(gomock.Any(), "tok").Return("u1", nil),
				m.tenants.EXPECT().FindTenant(gomock.Any(), "T1").Return(acme, nil),
				m.items.EXPECT().FindItem(gomock.Any(), folderKey).Return(&folder, nil),
				m.access.EXPECT().Check(gomock.Any(), "u1", edit, folderObject).Return(true, nil),
			)
		}},
		"an unknown caller reads nothing": {kind: model.ItemFolder, permission: edit, wantErr: apperror.ErrUnauthenticated, setup: func(m authorizeMocks) {
			m.callers.EXPECT().Identify(gomock.Any(), "tok").Return("", apperror.ErrUnauthenticated)
		}},
		"a suspended tenant: no item is read": {kind: model.ItemFolder, permission: edit, wantErr: apperror.ErrNotFound, setup: func(m authorizeMocks) {
			m.callers.EXPECT().Identify(gomock.Any(), "tok").Return("u1", nil)
			m.tenants.EXPECT().FindTenant(gomock.Any(), "T1").Return(&model.Tenant{ID: "t1", Status: model.TenantSuspended}, nil)
		}},
		"no such item is not checked": {kind: model.ItemFolder, permission: edit, wantErr: apperror.ErrNotFound, setup: func(m authorizeMocks) {
			m.callers.EXPECT().Identify(gomock.Any(), "tok").Return("u1", nil)
			m.tenants.EXPECT().FindTenant(gomock.Any(), "T1").Return(acme, nil)
			m.items.EXPECT().FindItem(gomock.Any(), folderKey).Return(nil, nil)
		}},
		"the item store is down": {kind: model.ItemFolder, permission: edit, wantErr: apperror.ErrUnavailable, setup: func(m authorizeMocks) {
			m.callers.EXPECT().Identify(gomock.Any(), "tok").Return("u1", nil)
			m.tenants.EXPECT().FindTenant(gomock.Any(), "T1").Return(acme, nil)
			m.items.EXPECT().FindItem(gomock.Any(), folderKey).Return(nil, boom)
		}},
		"refused, but may view the folder": {kind: model.ItemFolder, permission: edit, wantErr: apperror.ErrPermissionDenied, setup: func(m authorizeMocks) {
			m.callers.EXPECT().Identify(gomock.Any(), "tok").Return("u1", nil)
			m.tenants.EXPECT().FindTenant(gomock.Any(), "T1").Return(acme, nil)
			m.items.EXPECT().FindItem(gomock.Any(), folderKey).Return(&folder, nil)
			gomock.InOrder(
				m.access.EXPECT().Check(gomock.Any(), "u1", edit, folderObject).Return(false, nil),
				m.access.EXPECT().Check(gomock.Any(), "u1", view, folderObject).Return(true, nil),
			)
		}},
		"refused, and may not view the document": {kind: model.ItemDocument, permission: documentEdit, wantErr: apperror.ErrNotFound, setup: func(m authorizeMocks) {
			m.callers.EXPECT().Identify(gomock.Any(), "tok").Return("u1", nil)
			m.tenants.EXPECT().FindTenant(gomock.Any(), "T1").Return(acme, nil)
			m.items.EXPECT().FindItem(gomock.Any(), documentKey).Return(&document, nil)
			gomock.InOrder(
				m.access.EXPECT().Check(gomock.Any(), "u1", documentEdit, documentObject).Return(false, nil),
				m.access.EXPECT().Check(gomock.Any(), "u1", documentView, documentObject).Return(false, nil),
			)
		}},
		"refused the view itself is checked once": {kind: model.ItemFolder, permission: view, wantErr: apperror.ErrNotFound, setup: func(m authorizeMocks) {
			m.callers.EXPECT().Identify(gomock.Any(), "tok").Return("u1", nil)
			m.tenants.EXPECT().FindTenant(gomock.Any(), "T1").Return(acme, nil)
			m.items.EXPECT().FindItem(gomock.Any(), folderKey).Return(&folder, nil)
			m.access.EXPECT().Check(gomock.Any(), "u1", view, folderObject).Return(false, nil)
		}},
		"the check fails closed, even with a yes": {kind: model.ItemFolder, permission: edit, wantErr: apperror.ErrUnavailable, setup: func(m authorizeMocks) {
			m.callers.EXPECT().Identify(gomock.Any(), "tok").Return("u1", nil)
			m.tenants.EXPECT().FindTenant(gomock.Any(), "T1").Return(acme, nil)
			m.items.EXPECT().FindItem(gomock.Any(), folderKey).Return(&folder, nil)
			m.access.EXPECT().Check(gomock.Any(), "u1", edit, folderObject).Return(true, boom)
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := authorizeMocks{
				callers: helpermocks.NewMockCallerIdentifier(ctrl),
				tenants: gatewaymocks.NewMockTenantRepository(ctrl),
				items:   gatewaymocks.NewMockItemRepository(ctrl),
				access:  gatewaymocks.NewMockAccessChecker(ctrl),
			}
			tc.setup(m)

			got, err := helper.NewTenantPermissionAuthorizer(m.callers, m.tenants, m.items, m.access).
				AuthorizeItem(context.Background(), "tok", model.ItemKey{TenantID: "T1", ID: "F1", Kind: tc.kind}, tc.permission)

			if diff := cmp.Diff(tc.want, got); diff != "" || !errors.Is(err, tc.wantErr) {
				t.Errorf("AuthorizeItem (-want +got):\n%s\nerror = %v, want %v", diff, err, tc.wantErr)
			}
		})
	}
}
