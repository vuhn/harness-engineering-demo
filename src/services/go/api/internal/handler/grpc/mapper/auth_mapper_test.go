package mapper_test

import (
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/mapper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

func TestToPasswordSignInInput(t *testing.T) {
	type inputCase struct {
		address string
		req     *apiv1.SignInRequest
		want    input.PasswordSignIn
	}

	tests := map[string]inputCase{
		"every field, as typed": {
			address: "10.0.0.7",
			req:     &apiv1.SignInRequest{Username: "Admin", Password: " Pw "},
			want:    input.PasswordSignIn{Username: "Admin", Password: " Pw ", ClientAddress: "10.0.0.7"},
		},
		"empty request": {address: "10.0.0.7", req: &apiv1.SignInRequest{}, want: input.PasswordSignIn{ClientAddress: "10.0.0.7"}},
		"nil request":   {req: nil, want: input.PasswordSignIn{}},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got := mapper.ToPasswordSignInInput(tc.address, tc.req)

			if got != tc.want {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestToSignInResponse(t *testing.T) {
	type responseCase struct {
		out  *output.PasswordSignIn
		want *apiv1.SignInResponse
	}

	tests := map[string]responseCase{
		"token and lifetime in seconds": {
			out:  &output.PasswordSignIn{AccessToken: "t", ExpiresIn: time.Hour},
			want: &apiv1.SignInResponse{AccessToken: "t", ExpiresIn: 3600},
		},
		// never claim a token lasts longer than it does
		"part of a second is dropped": {
			out:  &output.PasswordSignIn{AccessToken: "t", ExpiresIn: 1900 * time.Millisecond},
			want: &apiv1.SignInResponse{AccessToken: "t", ExpiresIn: 1},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got := mapper.ToSignInResponse(tc.out)

			if !proto.Equal(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
