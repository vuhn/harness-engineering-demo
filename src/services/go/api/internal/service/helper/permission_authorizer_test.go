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
)

func TestPermissionAuthorizer(t *testing.T) {
	type authorizeMocks struct {
		tokens *gatewaymocks.MockTokenVerifier
		users  *gatewaymocks.MockUserRepository
		access *gatewaymocks.MockAccessChecker
	}
	type authorizeCase struct {
		setup   func(m authorizeMocks)
		wantID  string
		wantErr error
	}
	const key = model.PermissionPlatformTenantList
	boom := errors.New("boom")
	active := &model.User{ID: "u1", Status: model.UserActive}

	tests := map[string]authorizeCase{
		"allowed": {wantID: "u1", setup: func(m authorizeMocks) {
			gomock.InOrder(
				m.tokens.EXPECT().VerifyToken(gomock.Any(), "tok").Return("u1", nil),
				m.users.EXPECT().FindUserByID(gomock.Any(), "u1").Return(active, nil),
				m.access.EXPECT().Check(gomock.Any(), "u1", key, model.PlatformObject).Return(true, nil),
			)
		}},
		"refused token reads nothing": {wantErr: apperror.ErrUnauthenticated, setup: func(m authorizeMocks) {
			m.tokens.EXPECT().VerifyToken(gomock.Any(), "tok").Return("", boom)
		}},
		"token without a user reads nothing": {wantErr: apperror.ErrUnauthenticated, setup: func(m authorizeMocks) {
			m.tokens.EXPECT().VerifyToken(gomock.Any(), "tok").Return("", nil)
		}},
		"missing user is not checked": {wantErr: apperror.ErrUnauthenticated, setup: func(m authorizeMocks) {
			m.tokens.EXPECT().VerifyToken(gomock.Any(), "tok").Return("u1", nil)
			m.users.EXPECT().FindUserByID(gomock.Any(), "u1").Return(nil, nil)
		}},
		"deactivated user is not checked": {wantErr: apperror.ErrUnauthenticated, setup: func(m authorizeMocks) {
			m.tokens.EXPECT().VerifyToken(gomock.Any(), "tok").Return("u1", nil)
			m.users.EXPECT().FindUserByID(gomock.Any(), "u1").Return(&model.User{ID: "u1", Status: model.UserDeactivated}, nil)
		}},
		"user store down": {wantErr: apperror.ErrUnavailable, setup: func(m authorizeMocks) {
			m.tokens.EXPECT().VerifyToken(gomock.Any(), "tok").Return("u1", nil)
			m.users.EXPECT().FindUserByID(gomock.Any(), "u1").Return(nil, boom)
		}},
		"not allowed": {wantErr: apperror.ErrPermissionDenied, setup: func(m authorizeMocks) {
			m.tokens.EXPECT().VerifyToken(gomock.Any(), "tok").Return("u1", nil)
			m.users.EXPECT().FindUserByID(gomock.Any(), "u1").Return(active, nil)
			m.access.EXPECT().Check(gomock.Any(), "u1", key, model.PlatformObject).Return(false, nil)
		}},
		"check fails closed, even with a yes": {wantErr: apperror.ErrUnavailable, setup: func(m authorizeMocks) {
			m.tokens.EXPECT().VerifyToken(gomock.Any(), "tok").Return("u1", nil)
			m.users.EXPECT().FindUserByID(gomock.Any(), "u1").Return(active, nil)
			m.access.EXPECT().Check(gomock.Any(), "u1", key, model.PlatformObject).Return(true, boom)
		}},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := authorizeMocks{
				tokens: gatewaymocks.NewMockTokenVerifier(ctrl),
				users:  gatewaymocks.NewMockUserRepository(ctrl),
				access: gatewaymocks.NewMockAccessChecker(ctrl),
			}
			tc.setup(m)

			id, err := helper.NewPermissionAuthorizer(m.tokens, m.users, m.access).
				Authorize(context.Background(), "tok", key, model.PlatformObject)

			if id != tc.wantID || !errors.Is(err, tc.wantErr) {
				t.Errorf("Authorize = %q, %v, want %q, %v", id, err, tc.wantID, tc.wantErr)
			}
		})
	}
}

// The second check reads the user from the unit of work, never the pool.
func TestPermissionAuthorizerConfirm(t *testing.T) {
	type confirmMocks struct {
		inUnit *gatewaymocks.MockUserRepository
		access *gatewaymocks.MockAccessChecker
	}
	type confirmCase struct {
		setup   func(m confirmMocks)
		wantErr error
	}
	const key = model.PermissionPlatformAdminGrant
	active := &model.User{ID: "u1", Status: model.UserActive}
	tests := map[string]confirmCase{
		"still allowed": {setup: func(m confirmMocks) {
			m.inUnit.EXPECT().FindUserByID(gomock.Any(), "u1").Return(active, nil)
			m.access.EXPECT().Check(gomock.Any(), "u1", key, model.PlatformObject).Return(true, nil)
		}},
		"deactivated meanwhile": {wantErr: apperror.ErrUnauthenticated, setup: func(m confirmMocks) {
			m.inUnit.EXPECT().FindUserByID(gomock.Any(), "u1").Return(&model.User{ID: "u1", Status: model.UserDeactivated}, nil)
		}},
		"revoked meanwhile": {wantErr: apperror.ErrPermissionDenied, setup: func(m confirmMocks) {
			m.inUnit.EXPECT().FindUserByID(gomock.Any(), "u1").Return(active, nil)
			m.access.EXPECT().Check(gomock.Any(), "u1", key, model.PlatformObject).Return(false, nil)
		}},
		"the check fails": {wantErr: apperror.ErrUnavailable, setup: func(m confirmMocks) {
			m.inUnit.EXPECT().FindUserByID(gomock.Any(), "u1").Return(active, nil)
			m.access.EXPECT().Check(gomock.Any(), "u1", key, model.PlatformObject).Return(false, errors.New("down"))
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := confirmMocks{inUnit: gatewaymocks.NewMockUserRepository(ctrl), access: gatewaymocks.NewMockAccessChecker(ctrl)}
			tc.setup(m)
			authorizer := helper.NewPermissionAuthorizer(gatewaymocks.NewMockTokenVerifier(ctrl),
				gatewaymocks.NewMockUserRepository(ctrl), m.access)

			err := authorizer.Confirm(context.Background(), m.inUnit, "u1", key, model.PlatformObject)

			if !errors.Is(err, tc.wantErr) {
				t.Errorf("Confirm = %v, want %v", err, tc.wantErr)
			}
		})
	}
}
