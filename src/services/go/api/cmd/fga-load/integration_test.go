package main

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/openfga/go-sdk/client"
	"go.uber.org/mock/gomock"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	gatewaymocks "github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/openfga"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/openfga/openfgatest"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/postgres"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/postgres/postgrestest"
	"github.com/vuhn/harness-engineering-demo/api/internal/service"
	"github.com/vuhn/harness-engineering-demo/api/internal/service/helper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
)

// seeded users and tenants
const (
	admin   = "00000001-0000-4000-8000-000000000001"
	alice   = "00000001-0000-4000-8000-000000000002"
	david   = "00000001-0000-4000-8000-000000000005" // custom role in Acme
	acme    = "tenant:00000002-0000-4000-8000-000000000001"
	globex  = "tenant:00000002-0000-4000-8000-000000000002"
	initech = "tenant:00000002-0000-4000-8000-000000000003"
)

type system struct {
	cfg    config
	db     *pgxpool.Pool
	client *client.OpenFgaClient
}

// newSystem is a seeded throwaway database and an empty throwaway store.
func newSystem(t *testing.T) system {
	t.Helper()
	dsl, err := os.ReadFile("../../openfga/model.fga")
	if err != nil {
		t.Fatal(err)
	}
	fga := openfgatest.NewStore(t, string(dsl))
	url := postgrestest.NewDatabase(t, "../../migrations")
	postgrestest.Seed(t, url, "../../seeds")
	db, err := postgres.Open(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	c, err := openfga.NewClient(fga)
	if err != nil {
		t.Fatal(err)
	}
	return system{cfg: config{databaseURL: url, fga: fga, pageSize: 2}, db: db, client: c}
}

func (s system) allowed(t *testing.T, userID, key, object string) bool {
	t.Helper()
	res, err := s.client.Check(context.Background()).Body(client.ClientCheckRequest{User: "user:" + userID, Relation: key, Object: object}).Execute()
	if err != nil {
		t.Fatal(err)
	}
	return res.GetAllowed()
}

func (s system) exec(t *testing.T, statement string) {
	t.Helper()
	if _, err := s.db.Exec(context.Background(), statement); err != nil {
		t.Fatal(err)
	}
}

// The whole command: what each seed user may do after a load, and after another.
func TestIntegrationLoad(t *testing.T) {
	s := newSystem(t)
	s.exec(t, "UPDATE tenants SET status = 'suspended' WHERE name = 'Globex'")
	s.exec(t, "UPDATE tenants SET status = 'deleted', deleted_at = now() WHERE name = 'Initech'")
	s.exec(t, "UPDATE tenant_features SET enabled = false WHERE tenant_id = (SELECT id FROM tenants WHERE name = 'Acme')")

	// more admins than a page holds; a deactivated one keeps the tuple
	s.exec(t, "INSERT INTO platform_admins (user_id) SELECT id FROM users WHERE username IN ('bob', 'carol')")
	s.exec(t, "UPDATE users SET status = 'deactivated' WHERE username IN ('admin', 'carol')")

	// 3 admins; 1 active tenant, 2 switches on; 14 memberships
	want := output.AccessLoader{PlatformAdmins: 3, Tenants: 3, Memberships: 14, Tuples: 20}
	for range 2 {
		got, err := load(context.Background(), s.cfg)
		if err != nil {
			t.Fatal(err)
		}
		if *got != want {
			t.Errorf("run = %+v, want %+v", *got, want)
		}
	}

	const carol = "00000001-0000-4000-8000-000000000004"
	type checkCase struct {
		user   string
		key    string
		object string
		want   bool
	}
	tests := map[string]checkCase{
		"a deactivated platform admin":       {user: admin, key: "platform.tenant.create", object: "platform:main", want: true},
		"an admin on the second page":        {user: carol, key: "platform.tenant.create", object: "platform:main", want: true},
		"a tenant admin on the platform":     {user: alice, key: "platform.tenant.create", object: "platform:main"},
		"a tenant admin in their tenant":     {user: alice, key: "tenant.member.invite", object: acme, want: true},
		"a custom role is a member":          {user: david, key: "tenant.profile.view", object: acme, want: true},
		"a custom role is no tenant admin":   {user: david, key: "tenant.member.invite", object: acme},
		"the assistant is off":               {user: alice, key: "tenant.tool.web_search.use", object: acme},
		"a member of a suspended tenant":     {user: alice, key: "tenant.profile.view", object: globex},
		"a member of a deleted tenant":       {user: david, key: "tenant.profile.view", object: initech},
		"the platform admin inside a tenant": {user: admin, key: "tenant.profile.view", object: acme},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := s.allowed(t, tc.user, tc.key, tc.object); got != tc.want {
				t.Errorf("allowed = %v, want %v", got, tc.want)
			}
		})
	}
}

// T2.tla NoExtraAccess: a revoke that is running while the load starts stays
// revoked. The load must wait for it, not read the row it is about to remove.
func TestIntegrationLoadDoesNotRestoreARevokedTuple(t *testing.T) {
	s := newSystem(t)
	ctx := context.Background()
	if _, err := load(ctx, s.cfg); err != nil {
		t.Fatal(err)
	}
	work := postgres.NewUnitOfWork(s.db)
	writer := openfga.NewAccessWriter(s.client)
	loaded := make(chan error, 1)

	revoke := model.Locks{Access: model.AccessLockShared, PlatformAdmins: true}
	err := work.Do(ctx, revoke, func(ctx context.Context, _ gateway.Repositories) error {
		if err := writer.Apply(ctx, model.AccessChange{Deletes: []model.AccessTuple{helper.PlatformAdminTuple(admin)}}); err != nil {
			return err
		}
		go func() { _, err := load(ctx, s.cfg); loaded <- err }()
		// go on once the load waits for a lock, or has finished without waiting
		for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline) && len(loaded) == 0; time.Sleep(5 * time.Millisecond) {
			var blocked int
			if err := s.db.QueryRow(ctx, `SELECT count(*) FROM pg_stat_activity
				WHERE datname = current_database() AND wait_event_type = 'Lock'`).Scan(&blocked); err != nil {
				return err
			}
			if blocked > 0 {
				break
			}
		}
		// outside this transaction, so it takes effect as the commit would
		_, err := s.db.Exec(ctx, "DELETE FROM platform_admins")
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := <-loaded; err != nil {
		t.Fatal(err)
	}
	if s.allowed(t, admin, "platform.tenant.create", "platform:main") {
		t.Error("the load gave the revoked admin their access back")
	}
}

// A load that fails part way keeps what it wrote, and a second run completes it.
func TestIntegrationLoadAfterAFailedWrite(t *testing.T) {
	s := newSystem(t)
	ctx := context.Background()
	real := openfga.NewAccessWriter(s.client)
	failing := gatewaymocks.NewMockAccessWriter(gomock.NewController(t))
	gomock.InOrder(
		failing.EXPECT().Apply(gomock.Any(), gomock.Any()).DoAndReturn(real.Apply),
		failing.EXPECT().Apply(gomock.Any(), gomock.Any()).Return(apperror.ErrUnavailable),
	)
	loader := service.NewAccessLoaderService(postgres.NewUnitOfWork(s.db), failing, s.cfg.pageSize)
	if _, err := loader.LoadAccess(ctx, input.AccessLoader{}); !errors.Is(err, apperror.ErrUnavailable) {
		t.Fatalf("error = %v, want unavailable", err)
	}
	if !s.allowed(t, admin, "platform.tenant.create", "platform:main") || s.allowed(t, alice, "tenant.profile.view", acme) {
		t.Fatal("want only the first batch written")
	}
	if _, err := load(ctx, s.cfg); err != nil {
		t.Fatal(err)
	}
	if !s.allowed(t, alice, "tenant.profile.view", acme) {
		t.Error("the second run did not complete the load")
	}
}

func TestIntegrationLoadWithWrongKeyFails(t *testing.T) {
	s := newSystem(t)
	cfg := s.cfg
	cfg.fga.APIToken = "not-the-key"
	if _, err := load(context.Background(), cfg); !errors.Is(err, apperror.ErrUnavailable) {
		t.Errorf("error = %v, want unavailable", err)
	}
	if s.allowed(t, admin, "platform.tenant.create", "platform:main") {
		t.Error("a tuple was written")
	}
}
