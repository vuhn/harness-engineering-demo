package service_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"reflect"
	"testing"
	"time"

	"go.uber.org/mock/gomock"

	gatewaymocks "github.com/vuhn/harness-engineering-demo/api/domain/gateway/mocks"
	"github.com/vuhn/harness-engineering-demo/api/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/service"
	"github.com/vuhn/harness-engineering-demo/api/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/usecase/output"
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
		// wantLog is the step the log names; empty for no log
		wantLog string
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
			wantOut: &output.PasswordSignIn{AccessToken: "t", ExpiresIn: time.Hour},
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
			wantErr: model.ErrUnauthenticated,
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
			wantErr: model.ErrUnauthenticated,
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
			wantErr: model.ErrUnauthenticated,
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
			wantErr: model.ErrUnauthenticated,
		},
		"limited: nothing is read": {
			setup: func(m signInMocks) {
				m.limiter.EXPECT().Reserve(gomock.Any(), key).Return(model.ErrTooManyAttempts)
			},
			wantErr: model.ErrTooManyAttempts,
		},
		"store down: not counted": {
			setup: func(m signInMocks) {
				gomock.InOrder(
					m.limiter.EXPECT().Reserve(gomock.Any(), key).Return(nil),
					m.users.EXPECT().FindUser(gomock.Any(), "Admin").Return(nil, boom),
					m.limiter.EXPECT().Finish(gomock.Any(), key, model.SignInAbandoned),
				)
			},
			wantErr: model.ErrUnavailable,
			wantLog: "sign in: find user",
		},
		"verifier busy: not counted": {
			setup: func(m signInMocks) {
				gomock.InOrder(
					m.limiter.EXPECT().Reserve(gomock.Any(), key).Return(nil),
					m.users.EXPECT().FindUser(gomock.Any(), "Admin").Return(active, nil),
					m.passwords.EXPECT().Verify(gomock.Any(), "pw", "h").Return(false, model.ErrTooManyAttempts),
					m.limiter.EXPECT().Finish(gomock.Any(), key, model.SignInAbandoned),
				)
			},
			wantErr: model.ErrTooManyAttempts,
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
			wantErr: boom,
			wantLog: "sign in: issue token",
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

			var logged bytes.Buffer
			out, err := service.NewPasswordSignInService(m.limiter, m.users, m.passwords, m.tokens,
				slog.New(slog.NewJSONHandler(&logged, nil))).
				SignIn(context.Background(), input.PasswordSignIn{Username: "Admin", Password: "pw", ClientAddress: "10.0.0.7"})

			if !errors.Is(err, tc.wantErr) {
				t.Errorf("err = %v, want %v", err, tc.wantErr)
			}
			var entry struct{ Msg string }
			_ = json.Unmarshal(logged.Bytes(), &entry)
			if entry.Msg != tc.wantLog {
				t.Errorf("logged %q, want %q", entry.Msg, tc.wantLog)
			}
			if !reflect.DeepEqual(out, tc.wantOut) {
				t.Errorf("out = %+v, want %+v", out, tc.wantOut)
			}
		})
	}
}
