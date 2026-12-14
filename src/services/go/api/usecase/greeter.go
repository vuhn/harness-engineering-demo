// Package usecase lists the operations the service offers, as interfaces.
package usecase

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/usecase/output"
)

// Greeter greets a caller.
type Greeter interface {
	SayHello(ctx context.Context, in input.SayHello) (*output.SayHello, error)
}
