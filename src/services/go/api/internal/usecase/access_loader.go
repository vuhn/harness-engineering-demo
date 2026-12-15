package usecase

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
)

// AccessLoader adds to the access system everything the stored data implies.
// It removes nothing. It checks no permission: it is for the operator command
// cmd/fga-load only, and no handler or RPC may expose it.
type AccessLoader interface {
	LoadAccess(ctx context.Context, in input.AccessLoader) (*output.AccessLoader, error)
}
