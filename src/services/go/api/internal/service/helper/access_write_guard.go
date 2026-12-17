package helper

import (
	"context"
	"errors"
	"fmt"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	usecasehelper "github.com/vuhn/harness-engineering-demo/api/internal/usecase/helper"
)

// UnitAccessWriteGuard implements usecase/helper.AccessWriteGuard: the access
// system is written inside the unit of work, before it commits.
type UnitAccessWriteGuard struct {
	work   gateway.UnitOfWork
	writer gateway.AccessWriter
}

var _ usecasehelper.AccessWriteGuard = (*UnitAccessWriteGuard)(nil)

// NewUnitAccessWriteGuard builds the guard.
func NewUnitAccessWriteGuard(work gateway.UnitOfWork, writer gateway.AccessWriter) *UnitAccessWriteGuard {
	return &UnitAccessWriteGuard{work: work, writer: writer}
}

// Write implements usecase/helper.AccessWriteGuard.
func (g *UnitAccessWriteGuard) Write(ctx context.Context, locks model.Locks,
	change func(context.Context, gateway.Repositories) (*model.AccessChange, error)) error {
	err := g.work.Do(ctx, locks, func(ctx context.Context, repos gateway.Repositories) error {
		tuples, err := change(ctx, repos)
		if err != nil {
			return err
		}
		if tuples == nil {
			return nil
		}
		// A caller who goes away must not cut the write short: OpenFGA could
		// apply it while the rows roll back. The writer has its own time limit.
		if err := g.writer.Apply(context.WithoutCancel(ctx), *tuples); err != nil {
			return apperror.ErrUnavailable.WithCause(fmt.Errorf("write access: %w", err))
		}
		return nil
	})
	var known *apperror.AppError
	if err == nil || errors.As(err, &known) {
		return err
	}
	return apperror.ErrUnavailable.WithCause(fmt.Errorf("unit of work: %w", err))
}
