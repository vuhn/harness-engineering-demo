package integration

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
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
	"github.com/vuhn/harness-engineering-demo/api/internal/service"
	"github.com/vuhn/harness-engineering-demo/api/internal/service/helper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
)

// users and tenants of the base fixtures
const (
	admin   = "00000001-0000-4000-8000-000000000001"
	alice   = "00000001-0000-4000-8000-000000000002"
	david   = "00000001-0000-4000-8000-000000000005" // custom role in Acme
	acme    = "tenant:00000002-0000-4000-8000-000000000001"
	globex  = "tenant:00000002-0000-4000-8000-000000000002"
	initech = "tenant:00000002-0000-4000-8000-000000000003"
)

const carol = "00000001-0000-4000-8000-000000000004"

// items of the fixtures "items"
const (
	engineering = "00000004-0000-4000-8000-000000000002"
	design      = "00000004-0000-4000-8000-000000000003" // in Engineering
	sketch      = "00000004-0000-4000-8000-000000000005" // a document in Design
	old         = "00000004-0000-4000-8000-000000000006" // deleted
	plans       = "00000004-0000-4000-8000-000000000012" // in Globex
)

// records a page of the loader holds in these tests: fewer than the fixtures have
const pageSize = 2

type system struct {
	url    string
	fga    openfga.Config
	db     *pgxpool.Pool
	client *client.OpenFgaClient
}

// newSystem is a throwaway database with the base fixtures, then the datasets, and an empty throwaway store.
func newSystem(t *testing.T, datasets ...string) system {
	t.Helper()
	dsl, err := os.ReadFile(moduleDir + "/openfga/model.fga")
	if err != nil {
		t.Fatal(err)
	}
	fga := openfgatest.NewStore(t, string(dsl))
	url := newDatabase(t, datasets...)
	db, err := postgres.Open(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	c, err := openfga.NewClient(fga)
	if err != nil {
		t.Fatal(err)
	}
	return system{url: url, fga: fga, db: db, client: c}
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

// load runs the fga-load command and returns what it printed.
func (s system) load(t *testing.T) (string, error) {
	t.Helper()
	out, err := command(t, "fga-load", fgaEnv(s.url, s.fga)).CombinedOutput()
	return string(out), err
}

func (s system) mustLoad(t *testing.T) string {
	t.Helper()
	out, err := s.load(t)
	if err != nil {
		t.Fatalf("fga-load = %v\n%s", err, out)
	}
	return out
}

// A load that reads more than one page writes what every page holds.
func TestIntegrationLoadInPages(t *testing.T) {
	s := newSystem(t)
	s.exec(t, "INSERT INTO platform_admins (user_id) SELECT id FROM users WHERE username IN ('bob', 'carol')")

	loader := service.NewAccessLoaderService(postgres.NewUnitOfWork(s.db), openfga.NewAccessWriter(s.client), pageSize)
	got, err := loader.LoadAccess(context.Background(), input.AccessLoader{})

	// 3 platform admins, 3 tenants with 2 tuples each (active and assistant), 8 memberships: 17 tuples
	want := &output.AccessLoader{PlatformAdmins: 3, Tenants: 3, Memberships: 8, Tuples: 17}
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("LoadAccess (-want +got):\n%s", diff)
	}
	if !s.allowed(t, carol, "platform.tenant.create", "platform:main") {
		t.Error("an admin on the second page may not act")
	}
}

// Items are paged by tenant, then ID. The IDs of tenants are mixed in real data,
// so here one of Globex sorts before all of Acme: another order skips or repeats.
func TestIntegrationLoadItemsInPages(t *testing.T) {
	s := newSystem(t, "items")
	const early = "00000004-0000-4000-8000-000000000000"
	s.exec(t, "INSERT INTO document_items (tenant_id, id, kind, name, created_by) SELECT tenant_id, '"+early+"', kind, 'Early', created_by "+
		"FROM document_items WHERE id = '"+plans+"'")
	s.exec(t, "INSERT INTO document_item_paths (tenant_id, ancestor_id, descendant_id, depth) SELECT tenant_id, "+
		"CASE depth WHEN 0 THEN '"+early+"' ELSE ancestor_id END, '"+early+"', depth FROM document_item_paths WHERE descendant_id = '"+plans+"'")

	loader := service.NewAccessLoaderService(postgres.NewUnitOfWork(s.db), openfga.NewAccessWriter(s.client), pageSize)
	got, err := loader.LoadAccess(context.Background(), input.AccessLoader{})

	if err != nil || got.Items != 7 {
		t.Fatalf("LoadAccess = %+v, %v, want 7 items", got, err)
	}
	for _, id := range []string{engineering, design, early, plans} {
		if !s.allowed(t, bob, "tenant.folder.view", "folder:"+id) {
			t.Errorf("bob may not view folder %s", id)
		}
	}
}

// The whole command: what each fixture user may do after a load, and after another.
func TestIntegrationLoad(t *testing.T) {
	s := newSystem(t)
	s.exec(t, "UPDATE tenants SET status = 'suspended' WHERE name = 'Globex'")
	s.exec(t, "UPDATE tenants SET status = 'deleted', deleted_at = now() WHERE name = 'Initech'")
	s.exec(t, "UPDATE tenant_features SET enabled = false WHERE tenant_id = (SELECT id FROM tenants WHERE name = 'Acme')")

	// a deactivated admin keeps the tuple
	s.exec(t, "INSERT INTO platform_admins (user_id) SELECT id FROM users WHERE username IN ('bob', 'carol')")
	s.exec(t, "UPDATE users SET status = 'deactivated' WHERE username IN ('admin', 'carol')")

	// 3 admins; 1 active tenant, 2 switches on; 8 memberships
	const want = "loaded 14 tuples: 3 platform admins, 3 tenants, 8 memberships, 0 folders and documents\n"
	for range 2 {
		if got := s.mustLoad(t); got != want {
			t.Errorf("run = %q, want %q", got, want)
		}
	}

	type checkCase struct {
		user   string
		key    string
		object string
		want   bool
	}
	tests := map[string]checkCase{
		"a deactivated platform admin":       {user: admin, key: "platform.tenant.create", object: "platform:main", want: true},
		"a second platform admin":            {user: carol, key: "platform.tenant.create", object: "platform:main", want: true},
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

// The tuples of what is live: who may view it follows, and a deleted item has none.
func TestIntegrationLoadItems(t *testing.T) {
	s := newSystem(t, "items")

	// 1 platform admin, 3 tenants with 2, 8 memberships; 3 top-level folders with 2, 3 items inside with 3
	const want = "loaded 30 tuples: 1 platform admins, 3 tenants, 8 memberships, 6 folders and documents\n"
	for range 2 {
		if got := s.mustLoad(t); got != want {
			t.Errorf("run = %q, want %q", got, want)
		}
	}

	type checkCase struct {
		user   string
		key    string
		object string
		want   bool
	}
	tests := map[string]checkCase{
		"the owner of a top-level folder": {user: bob, key: "tenant.folder.move", object: "folder:" + engineering, want: true},
		"the owner of a folder inside":    {user: bob, key: "tenant.folder.view", object: "folder:" + design, want: true},
		"the owner of a document":         {user: bob, key: "tenant.document.view", object: "document:" + sketch, want: true},
		"the tenant admin":                {user: alice, key: "tenant.folder.view", object: "folder:" + engineering},
		"another member, on a document":   {user: carol, key: "tenant.document.view", object: "document:" + sketch},
		"the owner in another tenant":     {user: bob, key: "tenant.folder.view", object: "folder:" + plans, want: true},
		"the owner, on a deleted folder":  {user: bob, key: "tenant.folder.view", object: "folder:" + old},
		"a document is no folder":         {user: bob, key: "tenant.folder.view", object: "folder:" + sketch},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := s.allowed(t, tc.user, tc.key, tc.object); got != tc.want {
				t.Errorf("allowed = %v, want %v", got, tc.want)
			}
		})
	}
	parents, err := s.client.Read(context.Background()).Body(client.ClientReadRequest{User: ptr("folder:" + engineering),
		Relation: ptr("parent"), Object: ptr("folder:" + design)}).Execute()
	if err != nil || len(parents.GetTuples()) != 1 {
		t.Errorf("parent of Design = %v, %v, want Engineering", parents.GetTuples(), err)
	}
}

func ptr(s string) *string { return &s }

// T2.tla NoExtraAccess: a revoke that is running while the load starts stays
// revoked. The load must wait for it, not read the row it is about to remove.
func TestIntegrationLoadDoesNotRestoreARevokedTuple(t *testing.T) {
	s := newSystem(t)
	ctx := context.Background()
	s.mustLoad(t)
	work := postgres.NewUnitOfWork(s.db)
	writer := openfga.NewAccessWriter(s.client)
	loaded := make(chan error, 1)

	revoke := model.Locks{Access: model.AccessLockShared, PlatformAdmins: true}
	err := work.Do(ctx, revoke, func(ctx context.Context, _ gateway.Repositories) error {
		if err := writer.Apply(ctx, model.AccessChange{Deletes: []model.AccessTuple{helper.PlatformAdminTuple(admin)}}); err != nil {
			return err
		}
		load := command(t, "fga-load", fgaEnv(s.url, s.fga))
		if err := load.Start(); err != nil {
			return err
		}
		t.Cleanup(func() { _ = load.Process.Kill() })
		go func() { loaded <- load.Wait() }()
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
	loader := service.NewAccessLoaderService(postgres.NewUnitOfWork(s.db), failing, pageSize)
	if _, err := loader.LoadAccess(ctx, input.AccessLoader{}); !errors.Is(err, apperror.ErrUnavailable) {
		t.Fatalf("error = %v, want unavailable", err)
	}
	if !s.allowed(t, admin, "platform.tenant.create", "platform:main") || s.allowed(t, alice, "tenant.profile.view", acme) {
		t.Fatal("want only the first batch written")
	}
	s.mustLoad(t)
	if !s.allowed(t, alice, "tenant.profile.view", acme) {
		t.Error("the second run did not complete the load")
	}
}

func TestIntegrationLoadWithWrongKeyFails(t *testing.T) {
	s := newSystem(t)
	wrong := s
	wrong.fga.APIToken = "not-the-key"
	out, err := wrong.load(t)
	if err == nil || !strings.Contains(out, apperror.ErrUnavailable.Error()) {
		t.Errorf("fga-load = %v, %q, want it to fail as unavailable", err, out)
	}
	if s.allowed(t, admin, "platform.tenant.create", "platform:main") {
		t.Error("a tuple was written")
	}
}
