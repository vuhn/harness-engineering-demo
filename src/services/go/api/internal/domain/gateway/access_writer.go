package gateway

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
)

// AccessWriter changes who can do what.
type AccessWriter interface {
	// Apply adds and removes the tuples. A tuple already there, or already
	// gone, is not an error. A failure is returned as the store gave it; a large change
	// is sent in parts, so parts of it may then have been applied.
	Apply(ctx context.Context, change model.AccessChange) error
}
