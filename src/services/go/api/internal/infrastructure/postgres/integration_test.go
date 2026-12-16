package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/postgres"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/postgres/postgrestest"
)

const (
	acme   = "00000002-0000-4000-8000-000000000001"
	globex = "00000002-0000-4000-8000-000000000002"
)

// newUnitOfWork works on a seeded throwaway database.
func newUnitOfWork(t *testing.T) (*postgres.UnitOfWork, *pgxpool.Pool) {
	t.Helper()
	url := postgrestest.NewDatabase(t, "../../../migrations")
	postgrestest.Seed(t, url, "../../../seeds")
	pool, err := postgres.Open(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return postgres.NewUnitOfWork(pool), pool
}

func nothing(context.Context, gateway.Repositories) error { return nil }

// hold starts a unit of work that keeps its locks until the returned function
// is called.
func hold(t *testing.T, uow *postgres.UnitOfWork, locks model.Locks) (release func()) {
	t.Helper()
	entered, leave, done := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	go func() {
		done <- uow.Do(context.Background(), locks, func(context.Context, gateway.Repositories) error {
			close(entered)
			<-leave
			return nil
		})
	}()
	select {
	case <-entered:
	case err := <-done:
		t.Fatalf("the holder ended early: %v", err)
	}
	return func() {
		close(leave)
		if err := <-done; err != nil {
			t.Error(err)
		}
	}
}

// waits reports whether a unit of work with these locks has to wait: it is
// waiting for a lock in the database, or it ran.
func waits(t *testing.T, uow *postgres.UnitOfWork, pool *pgxpool.Pool, locks model.Locks) (bool, <-chan error) {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- uow.Do(context.Background(), locks, nothing) }()
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		if len(done) > 0 {
			return false, done
		}
		var blocked int
		err := pool.QueryRow(context.Background(), `SELECT count(*) FROM pg_stat_activity
			WHERE datname = current_database() AND wait_event_type = 'Lock'`).Scan(&blocked)
		if err != nil {
			t.Fatal(err)
		}
		if blocked > 0 {
			return true, done
		}
	}
	t.Fatal("the unit of work neither ran nor waited")
	return false, nil
}

type lockCase struct {
	held     model.Locks
	wanted   model.Locks
	wantWait bool
}

func runLockCases(t *testing.T, tests map[string]lockCase) {
	t.Helper()
	uow, pool := newUnitOfWork(t)
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			release := hold(t, uow, tc.held)
			waited, done := waits(t, uow, pool, tc.wanted)
			release()
			if err := <-done; err != nil {
				t.Error(err)
			}
			if waited != tc.wantWait {
				t.Errorf("waited = %v, want %v", waited, tc.wantWait)
			}
		})
	}
}

func TestIntegrationTenantWritersSerialize(t *testing.T) {
	writer := func(tenant string) model.Locks {
		return model.Locks{Access: model.AccessLockShared, TenantID: tenant}
	}
	admins := model.Locks{Access: model.AccessLockShared, PlatformAdmins: true}
	runLockCases(t, map[string]lockCase{
		"two writers of one tenant":          {held: writer(acme), wanted: writer(acme), wantWait: true},
		"writers of two tenants":             {held: writer(acme), wanted: writer(globex)},
		"two writers of the platform admins": {held: admins, wanted: admins, wantWait: true},
		"a tenant and the platform admins":   {held: writer(acme), wanted: admins},
	})
}

func TestIntegrationExclusiveAccessLockWaitsForShared(t *testing.T) {
	shared := model.Locks{Access: model.AccessLockShared}
	exclusive := model.Locks{Access: model.AccessLockExclusive}
	runLockCases(t, map[string]lockCase{
		"exclusive after shared":    {held: shared, wanted: exclusive, wantWait: true},
		"shared after exclusive":    {held: exclusive, wanted: shared, wantWait: true},
		"exclusive after exclusive": {held: exclusive, wanted: exclusive, wantWait: true},
		"shared after shared":       {held: shared, wanted: shared},
		"no lock beside exclusive":  {held: exclusive, wanted: model.Locks{}},
	})
}

func TestIntegrationUnknownAccessLockIsRefused(t *testing.T) {
	uow, _ := newUnitOfWork(t)
	ran := false
	err := uow.Do(context.Background(), model.Locks{Access: model.AccessLock(99)}, func(context.Context, gateway.Repositories) error {
		ran = true
		return nil
	})
	if err == nil || ran {
		t.Errorf("error = %v, ran = %v, want a refusal", err, ran)
	}
}

func TestIntegrationUnitOfWork(t *testing.T) {
	uow, pool := newUnitOfWork(t)
	boom := errors.New("boom")
	type uowCase struct {
		locks   model.Locks
		fn      func(context.Context, gateway.Repositories) error
		wantRan bool
		// wantFail is for the store's own errors, which have no domain name
		wantFail bool
		wantErr  error
	}
	exclusive := model.Locks{Access: model.AccessLockExclusive}
	tests := map[string]uowCase{
		"success":            {locks: exclusive, fn: nothing, wantRan: true},
		"the function fails": {locks: exclusive, fn: func(context.Context, gateway.Repositories) error { return boom }, wantRan: true, wantErr: boom},
		"the commit fails": {
			locks: exclusive,
			fn: func(ctx context.Context, _ gateway.Repositories) error {
				// cut the transaction's connection before it commits
				_, err := pool.Exec(ctx, `SELECT pg_terminate_backend(pid, 5000) FROM pg_stat_activity
					WHERE datname = current_database() AND state = 'idle in transaction'`)
				return err
			},
			wantRan:  true,
			wantFail: true,
		},
		"a tenant that does not exist": {
			locks:   model.Locks{Access: model.AccessLockExclusive, TenantID: "00000002-0000-4000-8000-0000000000ff"},
			fn:      nothing,
			wantErr: apperror.ErrNotFound,
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ran := false
			err := uow.Do(context.Background(), tc.locks, func(ctx context.Context, repos gateway.Repositories) error {
				ran = true
				return tc.fn(ctx, repos)
			})
			if (err != nil) != (tc.wantFail || tc.wantErr != nil) || tc.wantErr != nil && !errors.Is(err, tc.wantErr) || ran != tc.wantRan {
				t.Errorf("error = %v, ran = %v, want %v, %v", err, ran, tc.wantErr, tc.wantRan)
			}
			// every outcome releases the locks
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := uow.Do(ctx, exclusive, nothing); err != nil {
				t.Errorf("the lock was kept: %v", err)
			}
		})
	}
}

// A begin or a lock that fails is an error, whichever lock it is.
func TestIntegrationUnitOfWorkFailures(t *testing.T) {
	uow, pool := newUnitOfWork(t)
	closed, err := postgres.Open(context.Background(), pool.Config().ConnString())
	if err != nil {
		t.Fatal(err)
	}
	closed.Close()
	type failureCase struct {
		uow   *postgres.UnitOfWork
		held  model.Locks
		locks model.Locks
	}
	exclusive := model.Locks{Access: model.AccessLockExclusive}
	admins := model.Locks{PlatformAdmins: true}
	tests := map[string]failureCase{
		"begin":           {uow: postgres.NewUnitOfWork(closed)},
		"access lock":     {uow: uow, held: exclusive, locks: exclusive},
		"platform admins": {uow: uow, held: admins, locks: admins},
		"tenant lock":     {uow: uow, locks: model.Locks{TenantID: "not-a-uuid"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			release := hold(t, uow, tc.held)
			defer release()
			ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
			defer cancel()
			if err := tc.uow.Do(ctx, tc.locks, nothing); err == nil {
				t.Error("want an error")
			}
		})
	}
}

// The locks are free after a request is cancelled inside its unit of work. This
// cannot tell a rollback from pgx closing the connection: either frees them.
func TestIntegrationCancelledUnitOfWorkReleasesItsLocks(t *testing.T) {
	uow, _ := newUnitOfWork(t)
	exclusive := model.Locks{Access: model.AccessLockExclusive}
	ctx, cancel := context.WithCancel(context.Background())
	err := uow.Do(ctx, exclusive, func(ctx context.Context, _ gateway.Repositories) error {
		cancel()
		return ctx.Err()
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want cancelled", err)
	}
	next, stop := context.WithTimeout(context.Background(), 5*time.Second)
	defer stop()
	if err := uow.Do(next, exclusive, nothing); err != nil {
		t.Errorf("the lock was kept: %v", err)
	}
}

func TestIntegrationListAccessRecords(t *testing.T) {
	uow, _ := newUnitOfWork(t)
	type pageCase struct {
		limit int
	}
	tests := map[string]pageCase{"one at a time": {limit: 1}, "pages of 5": {limit: 5}, "one page": {limit: 1000}}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var admins, tenants, memberships int
			err := uow.Do(context.Background(), model.Locks{}, func(ctx context.Context, repos gateway.Repositories) error {
				for after := ""; ; {
					page, err := repos.AccessRecords.ListPlatformAdminIDs(ctx, after, tc.limit)
					if err != nil || len(page) == 0 {
						if err != nil {
							return err
						}
						break
					}
					admins, after = admins+len(page), page[len(page)-1]
				}
				for after := ""; ; {
					page, err := repos.AccessRecords.ListTenantAccess(ctx, after, tc.limit)
					if err != nil || len(page) == 0 {
						if err != nil {
							return err
						}
						break
					}
					tenants, after = tenants+len(page), page[len(page)-1].TenantID
				}
				for after := (model.MembershipKey{}); ; {
					page, err := repos.AccessRecords.ListMemberships(ctx, after, tc.limit)
					if err != nil || len(page) == 0 {
						return err
					}
					last := page[len(page)-1]
					memberships, after = memberships+len(page), model.MembershipKey{TenantID: last.TenantID, UserID: last.UserID}
				}
			})
			if err != nil {
				t.Fatal(err)
			}
			if admins != 1 || tenants != 3 || memberships != 14 {
				t.Errorf("admins, tenants, memberships = %d, %d, %d, want 1, 3, 14", admins, tenants, memberships)
			}
		})
	}
}

func TestIntegrationFindUserByID(t *testing.T) {
	type findCase struct {
		id   string
		want *model.User
	}
	url := postgrestest.NewDatabase(t, "../../../migrations")
	postgrestest.Seed(t, url, "../../../seeds")
	pool, err := postgres.Open(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	const admin = "00000001-0000-4000-8000-000000000001"
	tests := map[string]findCase{
		"a user, without the hash": {id: admin, want: &model.User{ID: admin, Status: model.UserActive}},
		"unknown":                  {id: "00000001-0000-4000-8000-0000000000ff"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := postgres.NewUserRepository(pool).FindUserByID(context.Background(), tc.id)

			if diff := cmp.Diff(tc.want, got); diff != "" || err != nil {
				t.Errorf("FindUserByID (-want +got):\n%s\nerror = %v", diff, err)
			}
		})
	}
}

// The function may have changed another store by the time it returns, so a
// caller who gave up meanwhile does not stop the commit.
func TestIntegrationUnitOfWorkCommitsAfterCancel(t *testing.T) {
	uow, pool := newUnitOfWork(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	err := uow.Do(ctx, model.Locks{TenantID: acme}, func(context.Context, gateway.Repositories) error {
		cancel()
		return nil
	})

	if err != nil {
		t.Fatal(err)
	}
	var held int
	if err := pool.QueryRow(context.Background(),
		"SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND state = 'idle in transaction'").
		Scan(&held); err != nil || held != 0 {
		t.Errorf("open transactions = %d, %v, want 0", held, err)
	}
}
