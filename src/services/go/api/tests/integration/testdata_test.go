package integration

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/testing/protocmp"
	"gopkg.in/yaml.v3"
)

// sharedPostgres is the Postgres container of this run; nil when the run is not an integration run.
var sharedPostgres *postgresContainer

// fixtureTables is every table a fixture file can fill, parents first. The
// file of a table is testdata/fixtures/<dataset>/<table>.yaml: a list of rows.
var fixtureTables = []string{"users", "platform_admins", "tenants", "tenant_features", "tenant_roles", "tenant_memberships",
	"document_items", "document_item_paths"}

// newDatabase is a new database in the Postgres container, with the migrations
// applied and the fixtures of the datasets loaded. A table's file in a later
// dataset replaces the one of an earlier dataset; "base" always comes first.
// The test is skipped unless make integration-test started the containers.
func newDatabase(t *testing.T, datasets ...string) string {
	t.Helper()
	if sharedPostgres == nil {
		t.Skip("TEST_INTEGRATION is not set: run make integration-test")
	}
	url := sharedPostgres.NewDatabase(t)
	loadFixtures(t, url, append([]string{"base"}, datasets...))
	return url
}

func loadFixtures(t *testing.T, databaseURL string, datasets []string) {
	t.Helper()
	files := map[string]string{}
	for _, dataset := range datasets {
		for _, table := range fixtureTables {
			path := filepath.Join("testdata", "fixtures", dataset, table+".yaml")
			if _, err := os.Stat(path); err == nil {
				files[table] = path
			}
		}
	}
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, table := range fixtureTables {
		if files[table] == "" {
			continue
		}
		var rows []map[string]any
		readYAML(t, files[table], &rows)
		for _, row := range rows {
			columns := make([]string, 0, len(row))
			for c := range row {
				columns = append(columns, c)
			}
			slices.Sort(columns)
			args := make([]any, len(columns))
			marks := make([]string, len(columns))
			for i, c := range columns {
				args[i] = row[c]
				marks[i] = fmt.Sprintf("$%d", i+1)
			}
			query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", table, strings.Join(columns, ", "), strings.Join(marks, ", "))
			if _, err := db.Exec(query, args...); err != nil {
				t.Fatalf("%s: %v", files[table], err)
			}
		}
	}
}

func readYAML(t *testing.T, path string, into any) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := yaml.Unmarshal(data, into); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

// diffProto is the go-cmp difference of two messages; a nil response, which is
// what a call that fails returns, is the same as an empty one.
func diffProto(want, got proto.Message, opts ...cmp.Option) string {
	if !got.ProtoReflect().IsValid() {
		got = got.ProtoReflect().Type().New().Interface()
	}
	return cmp.Diff(want, got, append(opts, protocmp.Transform())...)
}

// readCase reads testdata/cases/<name>.yaml: the request a test sends and the
// response it expects, written as protobuf JSON.
func readCase(t *testing.T, name string, request, response proto.Message) {
	t.Helper()
	path := filepath.Join("testdata", "cases", name+".yaml")
	var doc map[string]any
	readYAML(t, path, &doc)
	for key, message := range map[string]proto.Message{"request": request, "response": response} {
		if doc[key] == nil {
			continue // a case without a response is one that is answered with an error
		}
		data, err := json.Marshal(doc[key])
		if err != nil {
			t.Fatal(err)
		}
		if err := protojson.Unmarshal(data, message); err != nil {
			t.Fatalf("%s %s: %v", path, key, err)
		}
	}
}
