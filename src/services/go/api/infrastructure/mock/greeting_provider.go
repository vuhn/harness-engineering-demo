// Package mock adapts in-memory mock data to the gateways. It stands in for a
// real technology until one is chosen.
package mock

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/domain/model"
)

// GreetingProvider implements gateway.GreetingProvider with mock data.
type GreetingProvider struct{}

// NewGreetingProvider builds the mock provider.
func NewGreetingProvider() *GreetingProvider { return &GreetingProvider{} }

// Greeting returns the mock greeting.
func (*GreetingProvider) Greeting(context.Context) (*model.Greeting, error) {
	return &model.Greeting{Text: "hello"}, nil
}
