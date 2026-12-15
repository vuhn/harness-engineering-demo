package mapper

import (
	"time"

	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

// ToPasswordSignInInput maps the request and where it came from to the usecase input.
func ToPasswordSignInInput(clientAddress string, req *apiv1.SignInRequest) input.PasswordSignIn {
	return input.PasswordSignIn{Username: req.GetUsername(), Password: req.GetPassword(), ClientAddress: clientAddress}
}

// ToSignInResponse maps the usecase output to the response.
func ToSignInResponse(out *output.PasswordSignIn) *apiv1.SignInResponse {
	return &apiv1.SignInResponse{AccessToken: out.AccessToken, ExpiresIn: int32(out.ExpiresIn / time.Second)}
}
