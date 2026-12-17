package admin_test

import (
	"context"
	"errors"

	"go.uber.org/mock/gomock"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	gatewaymocks "github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	helpermocks "github.com/vuhn/harness-engineering-demo/api/internal/usecase/helper/mocks"
)

// writeMocks are what a service that changes access is built from.
type writeMocks struct {
	// t is told when a change answers an error that is no application error
	t          gomock.TestReporter
	authorizer *helpermocks.MockAuthorizer
	guard      *helpermocks.MockAccessWriteGuard
	tenants    *gatewaymocks.MockTenantStore
	users      *gatewaymocks.MockUserRepository
	members    *gatewaymocks.MockMembershipStore
	admins     *gatewaymocks.MockPlatformAdminStore
	activities *gatewaymocks.MockActivityRecorder
	// sent is what the service asked the guard to send
	sent *model.AccessChange
}

func newWriteMocks(ctrl *gomock.Controller) *writeMocks {
	return &writeMocks{
		t:          ctrl.T,
		authorizer: helpermocks.NewMockAuthorizer(ctrl),
		guard:      helpermocks.NewMockAccessWriteGuard(ctrl),
		tenants:    gatewaymocks.NewMockTenantStore(ctrl),
		users:      gatewaymocks.NewMockUserRepository(ctrl),
		members:    gatewaymocks.NewMockMembershipStore(ctrl),
		admins:     gatewaymocks.NewMockPlatformAdminStore(ctrl),
		activities: gatewaymocks.NewMockActivityRecorder(ctrl),
	}
}

func (m *writeMocks) allow(permission model.Permission) {
	m.authorizer.EXPECT().Authorize(gomock.Any(), "token", permission, model.PlatformObject).Return("actor", nil)
}

// write plays the guard over the mocked repositories: it runs the change under
// the locks and keeps the tuples.
func (m *writeMocks) write(locks model.Locks) {
	m.guard.EXPECT().Write(gomock.Any(), locks, gomock.Any()).DoAndReturn(
		func(ctx context.Context, _ model.Locks,
			change func(context.Context, gateway.Repositories) (*model.AccessChange, error)) error {
			sent, err := change(ctx, gateway.Repositories{Tenants: m.tenants, Users: m.users, Memberships: m.members,
				PlatformAdmins: m.admins})
			var known *apperror.AppError
			if err != nil && !errors.As(err, &known) {
				// the real guard would convert it, and hide where it failed
				m.t.Errorf("the change answered %v, not an application error", err)
			}
			if err == nil {
				m.sent = sent
			}
			return err
		})
}
