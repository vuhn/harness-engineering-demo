// Package gateway holds what the business asks of the outside, as interfaces.
package gateway

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/domain/model"
)

// GreetingProvider supplies the greeting the business uses.
type GreetingProvider interface {
	Greeting(ctx context.Context) (*model.Greeting, error)
}
