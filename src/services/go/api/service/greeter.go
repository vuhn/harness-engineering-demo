// Package service implements the usecases; all business logic lives here.
package service

import (
	"context"
	"fmt"

	"github.com/vuhn/harness-engineering-demo/api/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/usecase/helper"
	"github.com/vuhn/harness-engineering-demo/api/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/usecase/output"
)

const actionSayHello = "greeting.say_hello"

// GreeterService implements usecase.Greeter.
type GreeterService struct {
	authorizer helper.Authorizer
	greetings  gateway.GreetingProvider
}

// NewGreeterService builds the service from its collaborators.
func NewGreeterService(authorizer helper.Authorizer, greetings gateway.GreetingProvider) *GreeterService {
	return &GreeterService{authorizer: authorizer, greetings: greetings}
}

// SayHello authorizes, then reads the greeting through the gateway. The handler
// has already validated the input.
func (s *GreeterService) SayHello(ctx context.Context, in input.SayHello) (output.SayHello, error) {
	// S3: authorize; any error is a denial (fail closed).
	if err := s.authorizer.Authorize(ctx, in.Actor, actionSayHello); err != nil {
		return output.SayHello{}, model.ErrForbidden
	}
	// S4: read through the gateway and build the message.
	g, err := s.greetings.Greeting(ctx)
	if err != nil {
		return output.SayHello{}, fmt.Errorf("read greeting: %w", err)
	}
	msg := g.Text
	if in.Name != "" {
		msg = fmt.Sprintf("%s, %s", g.Text, in.Name)
	}
	return output.SayHello{Message: msg}, nil
}
