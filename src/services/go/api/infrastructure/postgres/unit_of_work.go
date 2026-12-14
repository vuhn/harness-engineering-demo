package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vuhn/harness-engineering-demo/api/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/domain/model"
)

// The advisory lock keys of the database. Every writer must use these.
const (
	accessLockKey         int64 = 7_010_001
	platformAdminsLockKey int64 = 7_010_002
)

// UnitOfWork implements gateway.UnitOfWork with a READ COMMITTED transaction.
type UnitOfWork struct {
	pool *pgxpool.Pool
}

var _ gateway.UnitOfWork = (*UnitOfWork)(nil)

// NewUnitOfWork returns a unit of work on the pool.
func NewUnitOfWork(pool *pgxpool.Pool) *UnitOfWork {
	return &UnitOfWork{pool: pool}
}

// Do implements gateway.UnitOfWork.
func (u *UnitOfWork) Do(ctx context.Context, locks model.Locks, fn func(context.Context, gateway.Repositories) error) error {
	if locks.TenantID != "" && locks.PlatformAdmins {
		return errors.New("a unit of work locks a tenant or the platform admins, not both")
	}
	tx, err := u.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return unavailable("begin", err)
	}
	// does nothing after a commit; a cancelled request still releases its locks
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()

	if err := lock(ctx, tx, locks); err != nil {
		return err
	}
	if err := fn(ctx, gateway.Repositories{AccessRecords: accessRecordRepository{tx: tx}}); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return unavailable("commit", err)
	}
	return nil
}

// lock takes the locks in one order, so that two units of work cannot each hold
// what the other waits for: the access lock, then the scope's lock.
func lock(ctx context.Context, tx pgx.Tx, locks model.Locks) error {
	var err error
	switch locks.Access {
	case model.AccessLockNone:
	case model.AccessLockShared:
		_, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock_shared($1)", accessLockKey)
	case model.AccessLockExclusive:
		_, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", accessLockKey)
	default:
		return fmt.Errorf("unknown access lock %d", locks.Access)
	}
	if err != nil {
		return unavailable("lock access", err)
	}
	if locks.TenantID != "" {
		// NO KEY UPDATE lets rows that only reference the tenant be inserted meanwhile
		var id string
		err := tx.QueryRow(ctx, "SELECT id FROM tenants WHERE id = $1 FOR NO KEY UPDATE", locks.TenantID).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("tenant: %w", model.ErrNotFound)
		}
		if err != nil {
			return unavailable("lock tenant", err)
		}
	}
	if locks.PlatformAdmins {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", platformAdminsLockKey); err != nil {
			return unavailable("lock platform admins", err)
		}
	}
	return nil
}

func unavailable(step string, err error) error {
	return fmt.Errorf("postgres: %s: %w: %w", step, model.ErrUnavailable, err)
}
