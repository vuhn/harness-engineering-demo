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

func TestTokenCallerIdentifier(t *testing.T) {
	type identifyMocks struct {
		tokens *gatewaymocks.MockTokenVerifier
		users  *gatewaymocks.MockUserRepository
	}
	type identifyCase struct {
		setup   func(m identifyMocks)
		wantID  string
		wantErr error
	}
	boom := errors.New("boom")
	tests := map[string]identifyCase{
		"an active user": {wantID: "u1", setup: func(m identifyMocks) {
			gomock.InOrder(
				m.tokens.EXPECT().VerifyToken(gomock.Any(), "tok").Return("u1", nil),
				m.users.EXPECT().FindUserByID(gomock.Any(), "u1").Return(&model.User{ID: "u1", Status: model.UserActive}, nil),
			)
		}},
		"a refused token reads nothing": {wantErr: apperror.ErrUnauthenticated, setup: func(m identifyMocks) {
			m.tokens.EXPECT().VerifyToken(gomock.Any(), "tok").Return("u1", boom)
		}},
		"a token without a user reads nothing": {wantErr: apperror.ErrUnauthenticated, setup: func(m identifyMocks) {
			m.tokens.EXPECT().VerifyToken(gomock.Any(), "tok").Return("", nil)
		}},
		"a missing user": {wantErr: apperror.ErrUnauthenticated, setup: func(m identifyMocks) {
			m.tokens.EXPECT().VerifyToken(gomock.Any(), "tok").Return("u1", nil)
			m.users.EXPECT().FindUserByID(gomock.Any(), "u1").Return(nil, nil)
		}},
		"a deactivated user": {wantErr: apperror.ErrUnauthenticated, setup: func(m identifyMocks) {
			m.tokens.EXPECT().VerifyToken(gomock.Any(), "tok").Return("u1", nil)
			m.users.EXPECT().FindUserByID(gomock.Any(), "u1").Return(&model.User{ID: "u1", Status: model.UserDeactivated}, nil)
		}},
		"the user store is down": {wantErr: apperror.ErrUnavailable, setup: func(m identifyMocks) {
			m.tokens.EXPECT().VerifyToken(gomock.Any(), "tok").Return("u1", nil)
			m.users.EXPECT().FindUserByID(gomock.Any(), "u1").Return(&model.User{ID: "u1", Status: model.UserActive}, boom)
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := identifyMocks{tokens: gatewaymocks.NewMockTokenVerifier(ctrl), users: gatewaymocks.NewMockUserRepository(ctrl)}
			tc.setup(m)

			id, err := helper.NewTokenCallerIdentifier(m.tokens, m.users).Identify(context.Background(), "tok")

			if id != tc.wantID || !errors.Is(err, tc.wantErr) {
				t.Errorf("Identify = %q, %v, want %q, %v", id, err, tc.wantID, tc.wantErr)
			}
		})
	}
}
