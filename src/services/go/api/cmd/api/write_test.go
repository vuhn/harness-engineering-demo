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
