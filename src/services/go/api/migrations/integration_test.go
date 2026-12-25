// Integration tests of the SQL files against a real Postgres. Run: make db-test.
package migrations_test

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// newDatabase creates an empty database on the server of TEST_DATABASE_URL and
// drops it after the test, so the developer's own data is never touched.
func newDatabase(t *testing.T) *sql.DB {
	t.Helper()
	base := os.Getenv("TEST_DATABASE_URL")
	if base == "" {
		t.Skip("TEST_DATABASE_URL is not set: run make db-test")
	}
	open := func(dsn string) *sql.DB {
		db, err := sql.Open("pgx", dsn)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = db.Close() })
		return db
	}
	admin := open(base)
	name := fmt.Sprintf("kh_test_%d", time.Now().UnixNano())
	if _, err := admin.Exec("CREATE DATABASE " + name); err != nil {
		t.Fatal(err)
	}
	// cleanups run last first: the test database closes, then it is dropped
	t.Cleanup(func() {
		if _, err := admin.Exec("DROP DATABASE " + name + " WITH (FORCE)"); err != nil {
			t.Error(err)
		}
	})
	u, err := url.Parse(base)
	if err != nil {
		t.Fatal(err)
	}
	u.Path = "/" + name
	return open(u.String())
}

func provider(t *testing.T, db *sql.DB, dir string, opts ...goose.ProviderOption) *goose.Provider {
	t.Helper()
	p, err := goose.NewProvider(goose.DialectPostgres, db, os.DirFS(dir), opts...)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func migrate(t *testing.T, db *sql.DB) *goose.Provider {
	t.Helper()
	p := provider(t, db, ".")
	if _, err := p.Up(context.Background()); err != nil {
		t.Fatal(err)
	}
	return p
}

func seedDatabase(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := provider(t, db, "../seeds", goose.WithDisableVersioning(true)).Up(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func count(t *testing.T, db *sql.DB, query string) int {
	t.Helper()
	var n int
	if err := db.QueryRow(query).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

const tableCount = `SELECT count(*) FROM information_schema.tables
	WHERE table_schema = 'public' AND table_name <> 'goose_db_version'`

func TestIntegrationUpDownUp(t *testing.T) {
	db := newDatabase(t)
	ctx := context.Background()
	p := migrate(t, db)
	if got := count(t, db, tableCount); got != 16 {
		t.Fatalf("tables after up = %d, want 16", got)
	}
	if _, err := p.DownTo(ctx, 0); err != nil {
		t.Fatal(err)
	}
	if got := count(t, db, tableCount); got != 0 {
		t.Fatalf("tables after down = %d, want 0", got)
	}
	migrate(t, db)
	if got := count(t, db, tableCount); got != 16 {
		t.Fatalf("tables after the second up = %d, want 16", got)
	}
}

func TestIntegrationSeedTwiceChangesNothing(t *testing.T) {
	db := newDatabase(t)
	migrate(t, db)
	want := map[string]int{
		"users": 13, "platform_admins": 1, "tenants": 3, "tenant_features": 3, "tenant_roles": 2,
		"tenant_memberships": 14, "document_items": 48, "document_item_paths": 141,
		"document_tags": 9, "document_item_tags": 21, "document_item_comments": 9,
	}
	for range 2 {
		seedDatabase(t, db)
		for table, n := range want {
			if got := count(t, db, "SELECT count(*) FROM "+table); got != n {
				t.Errorf("%s has %d rows, want %d", table, got, n)
			}
		}
	}
	// every item but the root has a parent
	if n := count(t, db, `SELECT count(*) FROM document_items i WHERE kind <> 'root' AND NOT EXISTS
		(SELECT 1 FROM document_item_paths p WHERE p.tenant_id = i.tenant_id AND p.descendant_id = i.id AND p.depth = 1)`); n != 0 {
		t.Errorf("%d items have no parent", n)
	}
	if n := count(t, db, `SELECT count(*) FROM document_items i WHERE NOT EXISTS (SELECT 1 FROM tenant_memberships m
		WHERE m.tenant_id = i.tenant_id AND m.user_id = i.created_by)`); n != 0 {
		t.Errorf("%d items are owned by a non-member", n)
	}
	// only a folder's owner can create inside it, except directly under the root
	if n := count(t, db, `SELECT count(*) FROM document_item_paths p
		JOIN document_items child ON child.id = p.descendant_id
		JOIN document_items parent ON parent.id = p.ancestor_id
		WHERE p.depth = 1 AND parent.kind <> 'root' AND child.created_by <> parent.created_by`); n != 0 {
		t.Errorf("%d items sit in another user's folder", n)
	}
}

func TestIntegrationConstraints(t *testing.T) {
	db := newDatabase(t)
	migrate(t, db)
	seedDatabase(t, db)
	const (
		acme       = "00000002-0000-4000-8000-000000000001"
		globex     = "00000002-0000-4000-8000-000000000002"
		acmeRoot   = "00000004-0000-4000-8000-0000000003e8"
		acmeFolder = "00000004-0000-4000-8000-0000000003e9"
		acmeFile   = "00000004-0000-4000-8000-0000000003ee"
		// a folder that does not hold acmeFile
		otherFolder = "00000004-0000-4000-8000-0000000003eb"
		globexRole  = "00000003-0000-4000-8000-000000000002"
		alice       = "00000001-0000-4000-8000-000000000002"
		bob         = "00000001-0000-4000-8000-000000000003"
	)
	type constraintCase struct {
		statement      string
		wantConstraint string
	}
	tests := map[string]constraintCase{
		"a path across tenants": {
			statement:      fmt.Sprintf("INSERT INTO document_item_paths VALUES ('%s','%s','%s',5)", globex, acmeRoot, acmeFile),
			wantConstraint: "document_item_paths_tenant_id_",
		},
		"a second parent": {
			statement:      fmt.Sprintf("INSERT INTO document_item_paths VALUES ('%s','%s','%s',1)", acme, otherFolder, acmeFile),
			wantConstraint: `"document_item_paths_parent_key"`,
		},
		"a comment across tenants": {
			statement:      fmt.Sprintf("INSERT INTO document_item_comments (id,tenant_id,document_item_id,author_id,body) VALUES (gen_random_uuid(),'%s','%s','%s','x')", globex, acmeFile, alice),
			wantConstraint: "document_item_comments_tenant_id_",
		},
		"a tag of another tenant": {
			statement:      fmt.Sprintf("INSERT INTO document_item_tags SELECT '%s','%s',id FROM document_tags WHERE tenant_id='%s' LIMIT 1", acme, acmeFile, globex),
			wantConstraint: "document_item_tags_tenant_id_document_tag_id_fkey",
		},
		"a tag across tenants": {
			statement:      fmt.Sprintf("INSERT INTO document_item_tags SELECT '%s','%s',id FROM document_tags WHERE tenant_id='%s' LIMIT 1", globex, acmeFile, globex),
			wantConstraint: "document_item_tags_tenant_id_document_item_id_fkey",
		},
		"a chunk across tenants": {
			statement:      fmt.Sprintf("INSERT INTO document_item_chunks (tenant_id,document_item_id,ordinal,content,content_hash,embedding,embedding_model) VALUES ('%s','%s',0,'c','h',array_fill(1,ARRAY[1024])::vector,'m')", globex, acmeFile),
			wantConstraint: "document_item_chunks_tenant_id_",
		},
		"a message across tenants": {
			// the conversation exists, in Acme
			statement: fmt.Sprintf("WITH c AS (INSERT INTO assistant_conversations (id,tenant_id,user_id) VALUES (gen_random_uuid(),'%s','%s') RETURNING id) "+
				"INSERT INTO assistant_messages (id,tenant_id,conversation_id,role,content) SELECT gen_random_uuid(),'%s',id,'user','x' FROM c", acme, alice, globex),
			wantConstraint: "assistant_messages_tenant_id_",
		},
		"a second root": {
			statement:      fmt.Sprintf("INSERT INTO document_items (id,tenant_id,kind,name,created_by) VALUES (gen_random_uuid(),'%s','root','r','%s')", acme, alice),
			wantConstraint: "document_items_one_root_key",
		},
		"a file without a path": {
			statement:      fmt.Sprintf("INSERT INTO document_items (id,tenant_id,kind,name,created_by) VALUES (gen_random_uuid(),'%s','file','f','%s')", acme, alice),
			wantConstraint: "document_items_check",
		},
		"a role of another tenant": {
			statement:      fmt.Sprintf("UPDATE tenant_memberships SET role='custom', tenant_role_id='%s' WHERE tenant_id='%s' AND user_id='%s'", globexRole, acme, bob),
			wantConstraint: "tenant_memberships_tenant_id_tenant_role_id_fkey",
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := db.Exec(tc.statement)
			if err == nil || !strings.Contains(err.Error(), tc.wantConstraint) {
				t.Errorf("error = %v, want a violation of %s", err, tc.wantConstraint)
			}
		})
	}
}

// Each query checked here has an index it can use. Sequential scans are turned
// off, because most seeded tables are too small for the planner to prefer one.
func TestIntegrationQueriesUseIndexes(t *testing.T) {
	db := newDatabase(t)
	migrate(t, db)
	seedDatabase(t, db)
	db.SetMaxOpenConns(1)
	// enough files in the tenant that the name index is worth using
	if _, err := db.Exec(`INSERT INTO document_items (id, tenant_id, kind, name, path, content_type, size_bytes, created_by)
		SELECT gen_random_uuid(), '00000002-0000-4000-8000-000000000001', 'file', md5(g::text), 'bulk/' || g, 'text/plain', 1,
			'00000001-0000-4000-8000-000000000002'
		FROM generate_series(1, 20000) g`); err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{
		// enough users and tenants that walking a whole table costs more than an index
		`INSERT INTO users (id, username, display_name, password_hash)
			SELECT gen_random_uuid(), 'bulk' || g, 'Bulk ' || md5(g::text), 'x' FROM generate_series(1, 20000) g`,
		`INSERT INTO users (id, username, display_name, password_hash)
			VALUES (gen_random_uuid(), 'zzz-rare', 'Quixotic Zebra', 'x')`,
		`INSERT INTO tenants (id, name) SELECT gen_random_uuid(), 'Bulk ' || md5(g::text) FROM generate_series(1, 5000) g`,
		`INSERT INTO document_item_paths
			SELECT tenant_id, id, id, 0 FROM document_items WHERE path LIKE 'bulk/%'`,
		`INSERT INTO document_item_paths
			SELECT tenant_id, '00000004-0000-4000-8000-0000000003e9', id, 1 FROM document_items WHERE path LIKE 'bulk/%'`,
		`INSERT INTO document_item_chunks (tenant_id, document_item_id, ordinal, content, content_hash, embedding, embedding_model)
			SELECT tenant_id, id, 0, 'c', 'h', (SELECT array_agg(random())::vector(1024) FROM generate_series(1, 1024) WHERE i.id IS NOT NULL), 'm'
			FROM document_items i WHERE path LIKE 'bulk/%' LIMIT 2000`,
		"VACUUM ANALYZE",
	} {
		if _, err := db.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec("SET enable_seqscan = off"); err != nil {
		t.Fatal(err)
	}
	const (
		id     = "'00000002-0000-4000-8000-000000000001'"
		folder = "'00000004-0000-4000-8000-0000000003ea'"
	)
	type planCase struct {
		query     string
		wantIndex string
	}
	tests := map[string]planCase{
		// db-design.md Q3, Q6 and Q8, with their keyset and order
		"tenant list": {
			query: "SELECT id, name, status, created_at FROM tenants WHERE deleted_at IS NULL AND (lower(name), id) > (lower('B'), " + id + ") " +
				"ORDER BY lower(name), id LIMIT 51",
			wantIndex: "tenants_name_idx",
		},
		"own tenants": {
			query: "SELECT t.id, t.name, t.status, m.role FROM tenant_memberships m JOIN tenants t ON t.id = m.tenant_id " +
				"WHERE m.user_id = '00000001-0000-4000-8000-000000000002' AND t.status = 'active' AND (lower(t.name), t.id) > (lower('B'), " + id + ") " +
				"ORDER BY lower(t.name), t.id LIMIT 51",
			wantIndex: "tenant_memberships_user_idx",
		},
		"tenant members": {
			query: "SELECT u.id, u.username, u.display_name, u.status, m.role FROM tenant_memberships m " +
				"CROSS JOIN LATERAL (SELECT id, username, display_name, status FROM users WHERE id = m.user_id OFFSET 0) u " +
				"WHERE m.tenant_id=" + id + " AND lower(u.username) > 'a' ORDER BY lower(u.username) LIMIT 51",
			wantIndex: "tenant_memberships_pkey",
		},
		"user search": {
			query: "SELECT u.id, u.username, u.display_name, u.status, u.created_at, pa.user_id IS NOT NULL AS platform_admin " +
				"FROM users u LEFT JOIN platform_admins pa ON pa.user_id = u.id " +
				"WHERE (u.username ILIKE '%quixotic%' OR u.display_name ILIKE '%quixotic%') AND lower(u.username) > '' " +
				"ORDER BY lower(u.username) LIMIT 51",
			wantIndex: "users_search_trgm_idx",
		},
		"login": {query: "SELECT id FROM users WHERE lower(username) = 'alice'", wantIndex: "users_username_key"},
		"children": {
			query: "SELECT i.id, i.name FROM document_item_paths p JOIN document_items i ON i.tenant_id = p.tenant_id AND i.id = p.descendant_id JOIN users u ON u.id = i.created_by " +
				"WHERE p.tenant_id=" + id + " AND p.ancestor_id=" + folder + " AND p.depth = 1 AND i.deleted_at IS NULL AND i.created_by=" + id + " " +
				"AND (i.kind <> 'folder', i.name, i.id) > (false, 'a', " + id + ") ORDER BY (i.kind <> 'folder'), i.name, i.id LIMIT 50",
			wantIndex: "document_item_paths_children_idx",
		},
		"ancestors": {
			query:     "SELECT ancestor_id FROM document_item_paths WHERE tenant_id=" + id + " AND descendant_id=" + folder + " ORDER BY depth",
			wantIndex: "document_item_paths_descendant_idx",
		},
		"similarity": {
			query:     "SELECT document_item_id FROM document_item_chunks WHERE tenant_id=" + id + " ORDER BY embedding <=> array_fill(0.5, ARRAY[1024])::vector LIMIT 10",
			wantIndex: "document_item_chunks_embedding_idx",
		},
		"subtree":   {query: "SELECT descendant_id FROM document_item_paths WHERE tenant_id=" + id + " AND ancestor_id=" + id, wantIndex: "document_item_paths_pkey"},
		"owned":     {query: "SELECT id FROM document_items WHERE tenant_id=" + id + " AND created_by=" + id + " AND deleted_at IS NULL", wantIndex: "document_items_owner_idx"},
		"file name": {query: "SELECT id FROM document_items WHERE tenant_id=" + id + " AND name ILIKE '%budget%' AND deleted_at IS NULL", wantIndex: "document_items_name_trgm_idx"},
		"outbox":    {query: "SELECT id FROM outbox_events WHERE available_at <= now() ORDER BY available_at, id LIMIT 10 FOR UPDATE SKIP LOCKED", wantIndex: "outbox_events_due_idx"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			rows, err := db.Query("EXPLAIN (COSTS OFF) " + tc.query)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = rows.Close() }()
			plan := ""
			for rows.Next() {
				var line string
				if err := rows.Scan(&line); err != nil {
					t.Fatal(err)
				}
				plan += line + "\n"
			}
			if err := rows.Err(); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(plan, tc.wantIndex) {
				t.Errorf("plan does not use %s:\n%s", tc.wantIndex, plan)
			}
		})
	}
}
