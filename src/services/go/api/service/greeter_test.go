package service_test

import (
	"context"
	"errors"
	"testing"

	"go.uber.org/mock/gomock"

	gatewaymocks "github.com/vuhn/harness-engineering-demo/api/domain/gateway/mocks"
	"github.com/vuhn/harness-engineering-demo/api/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/service"
	helpermocks "github.com/vuhn/harness-engineering-demo/api/usecase/helper/mocks"
	"github.com/vuhn/harness-engineering-demo/api/usecase/input"
)

const action = "greeting.say_hello"

func TestSayHello(t *testing.T) {
	// sayHelloMocks groups the mocks so setup takes one argument.
	type sayHelloMocks struct {
		auth *helpermocks.MockActorAuthorizer
		prov *gatewaymocks.MockGreetingProvider
	}
	// sayHelloCase is one scenario. setup holds that scenario's own expectations, in the order of
	// the real flow. A mock call with no expectation fails the test, so "the gateway is not called
	// after a denial" needs no flag.
	type sayHelloCase struct {
		in      input.SayHello
		setup   func(m sayHelloMocks)
		wantMsg string
		wantErr error
	}

	boom := errors.New("boom")

	tests := map[string]sayHelloCase{
		"empty name": {
			in: input.SayHello{Actor: "a"},
			setup: func(m sayHelloMocks) {
				gomock.InOrder(
					m.auth.EXPECT().Authorize(gomock.Any(), "a", action).Return(nil),
					m.prov.EXPECT().Greeting(gomock.Any()).Return(&model.Greeting{Text: "hello"}, nil),
				)
			},
			wantMsg: "hello",
		},
		"with name": {
			in: input.SayHello{Actor: "a", Name: "Bo"},
			setup: func(m sayHelloMocks) {
				gomock.InOrder(
					m.auth.EXPECT().Authorize(gomock.Any(), "a", action).Return(nil),
					m.prov.EXPECT().Greeting(gomock.Any()).Return(&model.Greeting{Text: "hello"}, nil),
				)
			},
			wantMsg: "hello, Bo",
		},
		"denied: gateway not called": {
			in: input.SayHello{Actor: "a"},
			setup: func(m sayHelloMocks) {
				m.auth.EXPECT().Authorize(gomock.Any(), "a", action).Return(apperror.ErrPermissionDenied)
			},
			wantErr: apperror.ErrPermissionDenied,
		},
		"authorizer error fails closed: gateway not called": {
			in: input.SayHello{Actor: "a"},
			setup: func(m sayHelloMocks) {
				m.auth.EXPECT().Authorize(gomock.Any(), "a", action).Return(boom)
			},
			wantErr: apperror.ErrPermissionDenied,
		},
		"provider error": {
			in: input.SayHello{Actor: "a"},
			setup: func(m sayHelloMocks) {
				gomock.InOrder(
					m.auth.EXPECT().Authorize(gomock.Any(), "a", action).Return(nil),
					m.prov.EXPECT().Greeting(gomock.Any()).Return(nil, boom),
				)
			},
			wantErr: boom,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := sayHelloMocks{
				auth: helpermocks.NewMockActorAuthorizer(ctrl),
				prov: gatewaymocks.NewMockGreetingProvider(ctrl),
			}
			tc.setup(m)

			out, err := service.NewGreeterService(m.auth, m.prov).SayHello(context.Background(), tc.in)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			// no output comes with an error
			var msg string
			if out != nil {
				msg = out.Message
			}
			if msg != tc.wantMsg || (out == nil) != (tc.wantErr != nil) {
				t.Errorf("message = %q, want %q", msg, tc.wantMsg)
			}
		})
	}
}
