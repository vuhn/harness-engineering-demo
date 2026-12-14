package helper_test

import (
	"context"
	"errors"
	"testing"

	"go.uber.org/mock/gomock"

	gatewaymocks "github.com/vuhn/harness-engineering-demo/api/domain/gateway/mocks"
	"github.com/vuhn/harness-engineering-demo/api/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/service/helper"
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
	platform := model.Object{Type: model.ObjectPlatform, ID: model.PlatformID}
	const key = model.PermissionPlatformTenantList
	boom := errors.New("boom")
	active := &model.User{ID: "u1", Status: model.UserActive}

	tests := map[string]authorizeCase{
		"allowed": {wantID: "u1", setup: func(m authorizeMocks) {
			gomock.InOrder(
				m.tokens.EXPECT().VerifyToken(gomock.Any(), "tok").Return("u1", nil),
				m.users.EXPECT().FindUserByID(gomock.Any(), "u1").Return(active, nil),
				m.access.EXPECT().Check(gomock.Any(), "u1", key, platform).Return(true, nil),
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
			m.access.EXPECT().Check(gomock.Any(), "u1", key, platform).Return(false, nil)
		}},
		"check fails closed, even with a yes": {wantErr: apperror.ErrUnavailable, setup: func(m authorizeMocks) {
			m.tokens.EXPECT().VerifyToken(gomock.Any(), "tok").Return("u1", nil)
			m.users.EXPECT().FindUserByID(gomock.Any(), "u1").Return(active, nil)
			m.access.EXPECT().Check(gomock.Any(), "u1", key, platform).Return(true, boom)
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
				Authorize(context.Background(), "tok", key, platform)

			if id != tc.wantID || !errors.Is(err, tc.wantErr) {
				t.Errorf("Authorize = %q, %v, want %q, %v", id, err, tc.wantID, tc.wantErr)
			}
		})
	}
}
