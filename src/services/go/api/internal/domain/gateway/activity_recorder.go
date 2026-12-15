package gateway

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
)

// ActivityRecorder keeps a record of the changes made.
type ActivityRecorder interface {
	// Record writes down one change that was made. It cannot fail the change.
	Record(ctx context.Context, activity model.Activity)
}
