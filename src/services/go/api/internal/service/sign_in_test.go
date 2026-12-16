package service_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"go.uber.org/mock/gomock"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	gatewaymocks "github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/service"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
)

func TestPasswordSignIn(t *testing.T) {
	type signInMocks struct {
		limiter   *gatewaymocks.MockSignInLimiter
		users     *gatewaymocks.MockUserRepository
		passwords *gatewaymocks.MockPasswordVerifier
		tokens    *gatewaymocks.MockTokenIssuer
	}
	// Every case expects its Finish, so a path that keeps a reservation fails.
	type signInCase struct {
		setup   func(m signInMocks)
		wantOut *output.PasswordSignIn
		wantErr error
		// wantText is the whole error text, so that no two refusals can differ
		wantText string
	}

	key := model.SignInKey{Username: "admin", Address: "10.0.0.7"}
	active := &model.User{ID: "u1", PasswordHash: "h", Status: model.UserActive}
	deactivated := &model.User{ID: "u1", PasswordHash: "h", Status: model.UserDeactivated}
	boom := errors.New("boom")

	tests := map[string]signInCase{
		"right password of an active user": {
			setup: func(m signInMocks) {
				gomock.InOrder(
					m.limiter.EXPECT().Reserve(gomock.Any(), key).Return(nil),
					m.users.EXPECT().FindUser(gomock.Any(), "Admin").Return(active, nil),
					m.passwords.EXPECT().Verify(gomock.Any(), "pw", "h").Return(true, nil),
					m.tokens.EXPECT().IssueToken(gomock.Any(), "u1").Return(&model.AccessToken{Value: "t", ExpiresIn: time.Hour}, nil),
					m.limiter.EXPECT().Finish(gomock.Any(), key, model.SignInSucceeded),
				)
			},
			wantOut:  &output.PasswordSignIn{AccessToken: "t", ExpiresIn: time.Hour},
			wantText: "<nil>",
		},
		"wrong password": {
			setup: func(m signInMocks) {
				gomock.InOrder(
					m.limiter.EXPECT().Reserve(gomock.Any(), key).Return(nil),
					m.users.EXPECT().FindUser(gomock.Any(), "Admin").Return(active, nil),
					m.passwords.EXPECT().Verify(gomock.Any(), "pw", "h").Return(false, nil),
					m.limiter.EXPECT().Finish(gomock.Any(), key, model.SignInFailed),
				)
			},
			wantErr:  apperror.ErrInvalidCredentials,
			wantText: "invalid_credentials: invalid username or password",
		},
		"deactivated user: no token": {
			setup: func(m signInMocks) {
				gomock.InOrder(
					m.limiter.EXPECT().Reserve(gomock.Any(), key).Return(nil),
					m.users.EXPECT().FindUser(gomock.Any(), "Admin").Return(deactivated, nil),
					m.passwords.EXPECT().Verify(gomock.Any(), "pw", "h").Return(true, nil),
					m.limiter.EXPECT().Finish(gomock.Any(), key, model.SignInFailed),
				)
			},
			wantErr:  apperror.ErrInvalidCredentials,
			wantText: "invalid_credentials: invalid username or password",
		},
		"unknown user still costs a verification": {
			setup: func(m signInMocks) {
				gomock.InOrder(
					m.limiter.EXPECT().Reserve(gomock.Any(), key).Return(nil),
					m.users.EXPECT().FindUser(gomock.Any(), "Admin").Return(nil, nil),
					m.passwords.EXPECT().Verify(gomock.Any(), "pw", "").Return(false, nil),
					m.limiter.EXPECT().Finish(gomock.Any(), key, model.SignInFailed),
				)
			},
			wantErr:  apperror.ErrInvalidCredentials,
			wantText: "invalid_credentials: invalid username or password",
		},
		"no user is never signed in, whatever the verifier says": {
			setup: func(m signInMocks) {
				gomock.InOrder(
					m.limiter.EXPECT().Reserve(gomock.Any(), key).Return(nil),
					m.users.EXPECT().FindUser(gomock.Any(), "Admin").Return(nil, nil),
					m.passwords.EXPECT().Verify(gomock.Any(), "pw", "").Return(true, nil),
					m.limiter.EXPECT().Finish(gomock.Any(), key, model.SignInFailed),
				)
			},
			wantErr:  apperror.ErrInvalidCredentials,
			wantText: "invalid_credentials: invalid username or password",
		},
		"limited: nothing is read": {
			setup: func(m signInMocks) {
				m.limiter.EXPECT().Reserve(gomock.Any(), key).Return(apperror.ErrTooManyAttempts)
			},
			wantErr:  apperror.ErrTooManyAttempts,
			wantText: "sign in: too_many_attempts: too many attempts",
		},
		"store down: not counted": {
			setup: func(m signInMocks) {
				gomock.InOrder(
					m.limiter.EXPECT().Reserve(gomock.Any(), key).Return(nil),
					m.users.EXPECT().FindUser(gomock.Any(), "Admin").Return(nil, boom),
					m.limiter.EXPECT().Finish(gomock.Any(), key, model.SignInAbandoned),
				)
			},
			wantErr:  apperror.ErrUnavailable,
			wantText: "unavailable: unavailable: sign in: find user: boom",
		},
		"verifier busy: not counted": {
			setup: func(m signInMocks) {
				gomock.InOrder(
					m.limiter.EXPECT().Reserve(gomock.Any(), key).Return(nil),
					m.users.EXPECT().FindUser(gomock.Any(), "Admin").Return(active, nil),
					m.passwords.EXPECT().Verify(gomock.Any(), "pw", "h").Return(false, apperror.ErrTooManyAttempts),
					m.limiter.EXPECT().Finish(gomock.Any(), key, model.SignInAbandoned),
				)
			},
			wantErr:  apperror.ErrTooManyAttempts,
			wantText: "sign in: too_many_attempts: too many attempts",
		},
		"signing fails: not counted": {
			setup: func(m signInMocks) {
				gomock.InOrder(
					m.limiter.EXPECT().Reserve(gomock.Any(), key).Return(nil),
					m.users.EXPECT().FindUser(gomock.Any(), "Admin").Return(active, nil),
					m.passwords.EXPECT().Verify(gomock.Any(), "pw", "h").Return(true, nil),
					m.tokens.EXPECT().IssueToken(gomock.Any(), "u1").Return(nil, boom),
					m.limiter.EXPECT().Finish(gomock.Any(), key, model.SignInAbandoned),
				)
			},
			wantErr:  boom,
			wantText: "internal_error: internal error: sign in: issue token: boom",
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := signInMocks{
				limiter:   gatewaymocks.NewMockSignInLimiter(ctrl),
				users:     gatewaymocks.NewMockUserRepository(ctrl),
				passwords: gatewaymocks.NewMockPasswordVerifier(ctrl),
				tokens:    gatewaymocks.NewMockTokenIssuer(ctrl),
			}
			tc.setup(m)

			out, err := service.NewPasswordSignInService(m.limiter, m.users, m.passwords, m.tokens).
				SignIn(context.Background(), input.PasswordSignIn{Username: "Admin", Password: "pw", ClientAddress: "10.0.0.7"})

			if !errors.Is(err, tc.wantErr) || fmt.Sprint(err) != tc.wantText {
				t.Errorf("err = %v, want %v reading %q", err, tc.wantErr, tc.wantText)
			}
			if diff := cmp.Diff(tc.wantOut, out); diff != "" {
				t.Errorf("out (-want +got):\n%s", diff)
			}
		})
	}
}
