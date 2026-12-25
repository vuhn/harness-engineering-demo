package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
)

// The advisory lock keys of the database. Every writer must use these.
const (
	accessLockKey         int64 = 7_010_001
	platformAdminsLockKey int64 = 7_010_002
)

const commitTimeout = 3 * time.Second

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
		return err
	}
	// does nothing after a commit; a cancelled request still releases its locks
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()

	if err := lock(ctx, tx, locks); err != nil {
		return err
	}
	if err := fn(ctx, gateway.Repositories{
		AccessRecords:  accessRecordRepository{tx: tx},
		Tenants:        &TenantRepository{db: tx},
		Users:          &UserRepository{db: tx},
		Memberships:    &MembershipRepository{db: tx},
		PlatformAdmins: &PlatformAdminRepository{db: tx},
		Items:          &ItemRepository{db: tx},
	}); err != nil {
		return err
	}
	// fn may already have changed another store, so a caller who gives up now
	// does not stop the commit that keeps the two in step
	commitCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), commitTimeout)
	defer cancel()
	return tx.Commit(commitCtx)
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
		return err
	}
	if locks.TenantID != "" {
		// NO KEY UPDATE lets rows that only reference the tenant be inserted meanwhile
		var id string
		err := tx.QueryRow(ctx, "SELECT id FROM tenants WHERE id = $1 FOR NO KEY UPDATE", locks.TenantID).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return apperror.ErrNotFound
		}
		if err != nil {
			return err
		}
	}
	if locks.PlatformAdmins {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", platformAdminsLockKey); err != nil {
			return err
		}
	}
	return nil
}
