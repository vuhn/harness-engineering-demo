// Package mapper converts between gRPC messages and usecase inputs and outputs.
package mapper

import (
	"github.com/vuhn/harness-engineering-demo/api/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/usecase/output"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

// ToSayHelloInput maps the request and the caller's identity to the usecase input.
func ToSayHelloInput(actor string, req *apiv1.SayHelloRequest) input.SayHello {
	return input.SayHello{Actor: actor, Name: req.GetName()}
}

// ToSayHelloResponse maps the usecase output to the response.
func ToSayHelloResponse(out *output.SayHello) *apiv1.SayHelloResponse {
	return &apiv1.SayHelloResponse{Message: out.Message}
}
