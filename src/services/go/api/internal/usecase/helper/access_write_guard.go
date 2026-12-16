package helper

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
)

// AccessWriteGuard saves a change of records and the access tuples it implies
// together (layer-structure.md rule 12).
type AccessWriteGuard interface {
	// Write takes the locks, runs change, sends the tuples it returns, then
	// keeps what change stored. An error of change stores and sends nothing. A
	// failure to send stores nothing. A failure to keep the records leaves the
	// tuples sent: repeating the operation repairs that.
	//
	// An *apperror.AppError of change is returned as it is; any other failure is
	// apperror.ErrUnavailable.
	Write(ctx context.Context, locks model.Locks,
		change func(ctx context.Context, repos gateway.Repositories) (*model.AccessChange, error)) error
}
