package mapper_test

import (
	"testing"

	"github.com/vuhn/harness-engineering-demo/api/handler/grpc/mapper"
	"github.com/vuhn/harness-engineering-demo/api/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/usecase/output"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

func TestToSayHelloInput(t *testing.T) {
	type inputCase struct {
		actor string
		req   *apiv1.SayHelloRequest
		want  input.SayHello
	}

	tests := map[string]inputCase{
		"actor and name": {actor: "a", req: &apiv1.SayHelloRequest{Name: "Bo"}, want: input.SayHello{Actor: "a", Name: "Bo"}},
		"empty name":     {actor: "a", req: &apiv1.SayHelloRequest{}, want: input.SayHello{Actor: "a"}},
		"nil request":    {actor: "a", req: nil, want: input.SayHello{Actor: "a"}},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got := mapper.ToSayHelloInput(tc.actor, tc.req)

			if got != tc.want {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestToSayHelloResponse(t *testing.T) {
	type responseCase struct {
		out  *output.SayHello
		want string
	}

	tests := map[string]responseCase{
		"message":       {out: &output.SayHello{Message: "hello"}, want: "hello"},
		"empty message": {out: &output.SayHello{}, want: ""},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got := mapper.ToSayHelloResponse(tc.out).GetMessage()

			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
