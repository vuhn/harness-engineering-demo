package main

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"go.uber.org/mock/gomock"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	gatewaymocks "github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
)

// writeStores are the stores behind a call that changes access.
type writeStores struct {
	users   *gatewaymocks.MockUserRepository
	access  *gatewaymocks.MockAccessChecker
	tenants *gatewaymocks.MockTenantStore
	work    *gatewaymocks.MockUnitOfWork
	writer  *gatewaymocks.MockAccessWriter
}

func serveWrites(t *testing.T) (writeStores, *grpc.ClientConn) {
	t.Helper()
	ctrl := gomock.NewController(t)
	m := writeStores{
		users:   gatewaymocks.NewMockUserRepository(ctrl),
		access:  gatewaymocks.NewMockAccessChecker(ctrl),
		tenants: gatewaymocks.NewMockTenantStore(ctrl),
		work:    gatewaymocks.NewMockUnitOfWork(ctrl),
		writer:  gatewaymocks.NewMockAccessWriter(ctrl),
	}
	srv, err := newServer(config{tokenSecret: testSecret},
		stores{users: m.users, access: m.access, tenants: m.tenants, work: m.work, writer: m.writer},
		slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	return m, dial(t, srv)
}

func (m writeStores) check(key model.Permission, allowed bool, err error) {
	m.users.EXPECT().FindUserByID(gomock.Any(), "u1").Return(activeUser, nil)
	m.access.EXPECT().Check(gomock.Any(), "u1", key, model.PlatformObject).Return(allowed, err)
}

// unit plays the unit of work over the mocked stores.
func (m writeStores) unit(locks model.Locks) {
	m.work.EXPECT().Do(gomock.Any(), locks, gomock.Any()).DoAndReturn(
		func(ctx context.Context, _ model.Locks, fn func(context.Context, gateway.Repositories) error) error {
			return fn(ctx, gateway.Repositories{Tenants: m.tenants, Users: m.users})
		})
}

// writeCase is one call of an RPC that changes something.
type writeCase struct {
	token    string
	setup    func(m writeStores)
	wantCode codes.Code
}

// refusals are the answers every such RPC gives before it touches anything.
func refusals(token string, key model.Permission) map[string]writeCase {
	return map[string]writeCase{
		"no token":       {wantCode: codes.Unauthenticated, setup: func(writeStores) {}},
		"a forged token": {token: token + "x", wantCode: codes.Unauthenticated, setup: func(writeStores) {}},
		"not a platform admin": {token: token, wantCode: codes.PermissionDenied, setup: func(m writeStores) {
			m.check(key, false, nil)
		}},
		"the check fails": {token: token, wantCode: codes.Unavailable, setup: func(m writeStores) {
			m.check(key, false, errors.New("down"))
		}},
	}
}

func runWrites(t *testing.T, tests map[string]writeCase, call func(ctx context.Context, conn *grpc.ClientConn) error) {
	t.Helper()
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			m, conn := serveWrites(t)
			tc.setup(m)

			err := call(as(t, tc.token), conn)

			if status.Code(err) != tc.wantCode {
				t.Errorf("code = %v, want %v (%v)", status.Code(err), tc.wantCode, err)
			}
		})
	}
}

func TestCreateTenantEndToEnd(t *testing.T) {
	const user = "00000001-0000-4000-8000-000000000009"
	const key = model.PermissionPlatformTenantCreate
	token := issue(t)
	tests := refusals(token, key)
	tests["created"] = writeCase{token: token, wantCode: codes.OK, setup: func(m writeStores) {
		m.check(key, true, nil)
		m.unit(model.Locks{Access: model.AccessLockShared})
		m.users.EXPECT().FindUserByID(gomock.Any(), user).Return(&model.User{ID: user, Status: model.UserActive}, nil)
		m.tenants.EXPECT().CreateTenant(gomock.Any(), model.CreateTenantParams{Name: "New", AdminUserID: user}).
			Return(&model.Tenant{ID: "t9", Name: "New", Status: model.TenantActive}, nil)
		m.writer.EXPECT().Apply(gomock.Any(), gomock.Any()).Return(nil)
	}}
	tests["OpenFGA down"] = writeCase{token: token, wantCode: codes.Unavailable, setup: func(m writeStores) {
		m.check(key, true, nil)
		m.unit(model.Locks{Access: model.AccessLockShared})
		m.users.EXPECT().FindUserByID(gomock.Any(), user).Return(&model.User{ID: user, Status: model.UserActive}, nil)
		m.tenants.EXPECT().CreateTenant(gomock.Any(), gomock.Any()).
			Return(&model.Tenant{ID: "t9", Status: model.TenantActive}, nil)
		m.writer.EXPECT().Apply(gomock.Any(), gomock.Any()).Return(errors.New("down"))
	}}

	runWrites(t, tests, func(ctx context.Context, conn *grpc.ClientConn) error {
		_, err := adminv1.NewTenantServiceClient(conn).CreateTenant(ctx,
			&adminv1.CreateTenantRequest{Name: "New", AdminUserId: user})
		return err
	})
}

const tenantUUID = "00000002-0000-4000-8000-000000000001"

// found is a change of one tenant up to its lookup.
func (m writeStores) found(key model.Permission, tenant *model.Tenant) {
	m.check(key, true, nil)
	m.unit(model.Locks{Access: model.AccessLockShared, TenantID: tenantUUID})
	m.tenants.EXPECT().FindTenant(gomock.Any(), tenantUUID).Return(tenant, nil)
}

func TestRenameTenantEndToEnd(t *testing.T) {
	const key = model.PermissionPlatformTenantEdit
	token := issue(t)
	tests := refusals(token, key)
	tests["renamed"] = writeCase{token: token, wantCode: codes.OK, setup: func(m writeStores) {
		m.check(key, true, nil)
		m.tenants.EXPECT().RenameTenant(gomock.Any(), tenantUUID, "New").Return(&model.Tenant{ID: tenantUUID}, nil)
		m.tenants.EXPECT().CountMembers(gomock.Any(), []string{tenantUUID}).Return(nil, nil)
	}}
	runWrites(t, tests, func(ctx context.Context, conn *grpc.ClientConn) error {
		_, err := adminv1.NewTenantServiceClient(conn).RenameTenant(ctx,
			&adminv1.RenameTenantRequest{TenantId: tenantUUID, Name: "New"})
		return err
	})
}

func TestSetTenantAssistantEndToEnd(t *testing.T) {
	const key = model.PermissionPlatformTenantAssistantEdit
	token := issue(t)
	tests := refusals(token, key)
	tests["switched"] = writeCase{token: token, wantCode: codes.OK, setup: func(m writeStores) {
		m.found(key, &model.Tenant{ID: tenantUUID, Status: model.TenantActive})
		m.tenants.EXPECT().SetAssistant(gomock.Any(), gomock.Any()).Return(nil)
		m.tenants.EXPECT().CountMembers(gomock.Any(), []string{tenantUUID}).Return(nil, nil)
		m.writer.EXPECT().Apply(gomock.Any(), gomock.Any()).Return(nil)
	}}
	tests["deleted"] = writeCase{token: token, wantCode: codes.NotFound, setup: func(m writeStores) { m.found(key, nil) }}
	runWrites(t, tests, func(ctx context.Context, conn *grpc.ClientConn) error {
		_, err := adminv1.NewTenantServiceClient(conn).SetTenantAssistant(ctx,
			&adminv1.SetTenantAssistantRequest{TenantId: tenantUUID, Enabled: true})
		return err
	})
}

func TestSuspendTenantEndToEnd(t *testing.T) {
	const key = model.PermissionPlatformTenantSuspend
	token := issue(t)
	tests := refusals(token, key)
	tests["done"] = writeCase{token: token, wantCode: codes.OK, setup: func(m writeStores) {
		m.found(key, &model.Tenant{ID: tenantUUID, Name: "Acme", Status: model.TenantActive})
		m.tenants.EXPECT().SetStatus(gomock.Any(), tenantUUID, model.TenantSuspended).Return(nil)
		m.tenants.EXPECT().CountMembers(gomock.Any(), []string{tenantUUID}).Return(nil, nil)
		m.writer.EXPECT().Apply(gomock.Any(), gomock.Any()).Return(nil)
	}}
	tests["deleted before"] = writeCase{token: token, wantCode: codes.NotFound, setup: func(m writeStores) { m.found(key, nil) }}
	runWrites(t, tests, func(ctx context.Context, conn *grpc.ClientConn) error {
		_, err := adminv1.NewTenantServiceClient(conn).SuspendTenant(ctx,
			&adminv1.SuspendTenantRequest{TenantId: tenantUUID})
		return err
	})
}

func TestReactivateTenantEndToEnd(t *testing.T) {
	const key = model.PermissionPlatformTenantReactivate
	token := issue(t)
	tests := refusals(token, key)
	tests["done"] = writeCase{token: token, wantCode: codes.OK, setup: func(m writeStores) {
		m.found(key, &model.Tenant{ID: tenantUUID, Name: "Acme", Status: model.TenantActive})
		m.tenants.EXPECT().SetStatus(gomock.Any(), tenantUUID, model.TenantActive).Return(nil)
		m.tenants.EXPECT().CountMembers(gomock.Any(), []string{tenantUUID}).Return(nil, nil)
		m.writer.EXPECT().Apply(gomock.Any(), gomock.Any()).Return(nil)
	}}
	tests["deleted before"] = writeCase{token: token, wantCode: codes.NotFound, setup: func(m writeStores) { m.found(key, nil) }}
	runWrites(t, tests, func(ctx context.Context, conn *grpc.ClientConn) error {
		_, err := adminv1.NewTenantServiceClient(conn).ReactivateTenant(ctx,
			&adminv1.ReactivateTenantRequest{TenantId: tenantUUID})
		return err
	})
}

func TestDeleteTenantEndToEnd(t *testing.T) {
	const key = model.PermissionPlatformTenantDelete
	token := issue(t)
	tests := refusals(token, key)
	tests["done"] = writeCase{token: token, wantCode: codes.OK, setup: func(m writeStores) {
		m.found(key, &model.Tenant{ID: tenantUUID, Name: "Acme", Status: model.TenantActive})
		m.tenants.EXPECT().SetStatus(gomock.Any(), tenantUUID, model.TenantDeleted).Return(nil)
		m.writer.EXPECT().Apply(gomock.Any(), gomock.Any()).Return(nil)
	}}
	tests["deleted before"] = writeCase{token: token, wantCode: codes.NotFound, setup: func(m writeStores) { m.found(key, nil) }}
	runWrites(t, tests, func(ctx context.Context, conn *grpc.ClientConn) error {
		_, err := adminv1.NewTenantServiceClient(conn).DeleteTenant(ctx,
			&adminv1.DeleteTenantRequest{TenantId: tenantUUID, ConfirmName: "Acme"})
		return err
	})
}
