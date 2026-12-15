package grpchandler_test

import (
	"fmt"
	"testing"
	"time"

	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	grpchandler "github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc"
	validatormocks "github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/helper/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/input"
	usecasemocks "github.com/vuhn/harness-engineering-demo/api/internal/usecase/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

func TestSignIn(t *testing.T) {
	type signInMocks struct {
		signIn    *usecasemocks.MockPasswordSignIn
		validator *validatormocks.MockValidator
	}
	type signInCase struct {
		setup       func(m signInMocks, in input.PasswordSignIn)
		wantToken   string
		wantExpires int32
		wantCode    codes.Code
		wantErrMsg  string
	}

	answer := func(err error) func(signInMocks, input.PasswordSignIn) {
		return func(m signInMocks, in input.PasswordSignIn) {
			gomock.InOrder(
				m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil),
				m.signIn.EXPECT().SignIn(gomock.Any(), in).Return(nil, err),
			)
		}
	}
	tests := map[string]signInCase{
		"ok": {
			setup: func(m signInMocks, in input.PasswordSignIn) {
				gomock.InOrder(
					m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil),
					m.signIn.EXPECT().SignIn(gomock.Any(), in).Return(&output.PasswordSignIn{AccessToken: "t", ExpiresIn: time.Hour}, nil),
				)
			},
			wantToken: "t", wantExpires: 3600, wantCode: codes.OK,
		},
		"invalid input: usecase not called": {
			setup: func(m signInMocks, in input.PasswordSignIn) {
				m.validator.EXPECT().Validate(gomock.Any(), in).Return(apperror.ErrInvalidInput)
			},
			wantCode: codes.InvalidArgument, wantErrMsg: "invalid input",
		},
		"refused": {
			setup:    answer(fmt.Errorf("sign in: %w", apperror.ErrInvalidCredentials)),
			wantCode: codes.Unauthenticated, wantErrMsg: "invalid username or password",
		},
		"limited": {
			setup:    answer(fmt.Errorf("sign in: %w", apperror.ErrTooManyAttempts)),
			wantCode: codes.ResourceExhausted, wantErrMsg: "too many attempts",
		},
		"store down": {
			setup:    answer(fmt.Errorf("sign in: %w", apperror.ErrUnavailable)),
			wantCode: codes.Unavailable, wantErrMsg: "unavailable",
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := signInMocks{signIn: usecasemocks.NewMockPasswordSignIn(ctrl), validator: validatormocks.NewMockValidator(ctrl)}
			// no gateway and no connection in this context: the address is empty
			tc.setup(m, input.PasswordSignIn{Username: "Admin", Password: "pw"})

			h := grpchandler.NewAuthHandler(m.signIn, m.validator)
			resp, err := answered(&apiv1.SignInRequest{Username: "Admin", Password: "pw"}, h.SignIn)

			if got := status.Code(err); got != tc.wantCode {
				t.Errorf("code = %v, want %v", got, tc.wantCode)
			}
			if got := status.Convert(err).Message(); got != tc.wantErrMsg {
				t.Errorf("error message = %q, want %q", got, tc.wantErrMsg)
			}
			if resp.GetAccessToken() != tc.wantToken || resp.GetExpiresIn() != tc.wantExpires {
				t.Errorf("response = %q %d, want %q %d", resp.GetAccessToken(), resp.GetExpiresIn(), tc.wantToken, tc.wantExpires)
			}
		})
	}
}
