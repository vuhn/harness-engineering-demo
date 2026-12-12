package grpchandler_test

import (
	"context"
	"errors"
	"testing"

	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/vuhn/harness-engineering-demo/api/domain/model"
	grpchandler "github.com/vuhn/harness-engineering-demo/api/handler/grpc"
	validatormocks "github.com/vuhn/harness-engineering-demo/api/handler/grpc/helper/mocks"
	"github.com/vuhn/harness-engineering-demo/api/usecase/input"
	usecasemocks "github.com/vuhn/harness-engineering-demo/api/usecase/mocks"
	"github.com/vuhn/harness-engineering-demo/api/usecase/output"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

func TestSayHello(t *testing.T) {
	// sayHelloMocks groups the mocks so setup takes one argument.
	type sayHelloMocks struct {
		greeter   *usecasemocks.MockGreeter
		validator *validatormocks.MockValidator
	}
	// sayHelloCase is one scenario. setup holds that scenario's own expectations. A call with no
	// expectation fails the test, so "the usecase is not called for an invalid input" needs no flag.
	type sayHelloCase struct {
		req      *apiv1.SayHelloRequest
		setup    func(m sayHelloMocks)
		wantMsg  string // response message
		wantCode codes.Code
		// wantErrMsg is the exact status message; an unknown error is generic, so its text never leaks.
		wantErrMsg string
	}

	tests := map[string]sayHelloCase{
		"ok": {
			req: &apiv1.SayHelloRequest{Name: "Bo"},
			setup: func(m sayHelloMocks) {
				in := input.SayHello{Actor: "mock-user", Name: "Bo"}
				gomock.InOrder(
					m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil),
					m.greeter.EXPECT().SayHello(gomock.Any(), in).Return(output.SayHello{Message: "hello, Bo"}, nil),
				)
			},
			wantMsg:  "hello, Bo",
			wantCode: codes.OK,
		},
		"invalid input: usecase not called": {
			req: &apiv1.SayHelloRequest{Name: "x"},
			setup: func(m sayHelloMocks) {
				m.validator.EXPECT().Validate(gomock.Any(), input.SayHello{Actor: "mock-user", Name: "x"}).Return(model.ErrInvalidInput)
			},
			wantCode:   codes.InvalidArgument,
			wantErrMsg: "invalid input",
		},
		"usecase forbidden": {
			req: &apiv1.SayHelloRequest{Name: "Bo"},
			setup: func(m sayHelloMocks) {
				in := input.SayHello{Actor: "mock-user", Name: "Bo"}
				gomock.InOrder(
					m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil),
					m.greeter.EXPECT().SayHello(gomock.Any(), in).Return(output.SayHello{}, model.ErrForbidden),
				)
			},
			wantCode:   codes.PermissionDenied,
			wantErrMsg: "permission denied",
		},
		"usecase unknown error": {
			req: &apiv1.SayHelloRequest{},
			setup: func(m sayHelloMocks) {
				in := input.SayHello{Actor: "mock-user"}
				gomock.InOrder(
					m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil),
					m.greeter.EXPECT().SayHello(gomock.Any(), in).Return(output.SayHello{}, errors.New("db password leaked")),
				)
			},
			wantCode:   codes.Internal,
			wantErrMsg: "internal error",
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := sayHelloMocks{
				greeter:   usecasemocks.NewMockGreeter(ctrl),
				validator: validatormocks.NewMockValidator(ctrl),
			}
			tc.setup(m)

			resp, err := grpchandler.NewGreetingHandler(m.greeter, m.validator, "mock-user").SayHello(context.Background(), tc.req)

			if got := status.Code(err); got != tc.wantCode {
				t.Fatalf("code = %v, want %v (err: %v)", got, tc.wantCode, err)
			}
			if resp.GetMessage() != tc.wantMsg {
				t.Errorf("message = %q, want %q", resp.GetMessage(), tc.wantMsg)
			}
			if got := status.Convert(err).Message(); got != tc.wantErrMsg {
				t.Errorf("status message = %q, want %q", got, tc.wantErrMsg)
			}
		})
	}
}
