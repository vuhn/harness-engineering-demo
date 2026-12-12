// Package grpchandler is the gRPC delivery layer: decode, call one usecase,
// encode, map errors.
package grpchandler

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/handler/grpc/helper"
	"github.com/vuhn/harness-engineering-demo/api/handler/grpc/mapper"
	"github.com/vuhn/harness-engineering-demo/api/usecase"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

// GreetingHandler serves apiv1.GreetingService.
type GreetingHandler struct {
	apiv1.UnimplementedGreetingServiceServer
	greeter   usecase.Greeter
	validator helper.Validator
	actor     string
}

// NewGreetingHandler builds the handler. validator checks the input before the
// usecase runs. actor is the identity attached to
// every call; the skeleton has no authentication, so the composition root
// passes a fixed mock actor.
func NewGreetingHandler(greeter usecase.Greeter, validator helper.Validator, actor string) *GreetingHandler {
	return &GreetingHandler{greeter: greeter, validator: validator, actor: actor}
}

// SayHello implements apiv1.GreetingServiceServer.
func (h *GreetingHandler) SayHello(ctx context.Context, req *apiv1.SayHelloRequest) (*apiv1.SayHelloResponse, error) {
	in := mapper.ToSayHelloInput(h.actor, req)
	if err := h.validator.Validate(ctx, in); err != nil {
		return nil, helper.ToStatus(err)
	}
	out, err := h.greeter.SayHello(ctx, in)
	if err != nil {
		return nil, helper.ToStatus(err)
	}
	return mapper.ToSayHelloResponse(out), nil
}
