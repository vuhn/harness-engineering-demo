package postgres_test

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/postgres"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/postgres/postgrestest"
)

// The seeded items of Acme these tests use.
const (
	seededUser  = "00000001-0000-4000-8000-00000000000"
	itemsAlice  = seededUser + "2"
	itemsBob    = seededUser + "3"
	seededItem  = "00000004-0000-4000-8000-0000000003"
	acmeRoot    = seededItem + "e8"
	finance     = seededItem + "e9" // alice
	reports     = seededItem + "ea" // alice, in Finance
	engineering = seededItem + "eb" // bob
	design      = seededItem + "ec" // bob, in Engineering
	budget      = seededItem + "ee" // a document of alice, in Finance
	noItem      = "00000004-0000-4000-8000-ffffffffffff"
)

func newItemDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := postgrestest.NewDatabase(t, "../../../migrations")
	postgrestest.Seed(t, url, "../../../seeds")
	pool, err := postgres.Open(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func execute(t *testing.T, pool *pgxpool.Pool, statement string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), statement, args...); err != nil {
		t.Fatal(err)
	}
}

func TestIntegrationFindItem(t *testing.T) {
	type findCase struct {
		key  model.ItemKey
		want *model.Item
	}
	pool := newItemDatabase(t)
	execute(t, pool, "UPDATE document_items SET deleted_at = now() WHERE id = $1", design)
	repository := postgres.NewItemRepository(pool)

	tests := map[string]findCase{
		"a folder": {key: model.ItemKey{TenantID: acmeID, ID: finance, Kind: model.ItemFolder},
			want: &model.Item{ID: finance, TenantID: acmeID, Kind: model.ItemFolder, Name: "Finance", OwnerID: itemsAlice, OwnerName: "Alice"}},
		"a document": {key: model.ItemKey{TenantID: acmeID, ID: budget, Kind: model.ItemDocument},
			want: &model.Item{ID: budget, TenantID: acmeID, Kind: model.ItemDocument, Name: "budget.pdf",
				ContentType: "application/pdf", SizeBytes: 6144, OwnerID: itemsAlice, OwnerName: "Alice"}},
		"a folder asked for as a document": {key: model.ItemKey{TenantID: acmeID, ID: finance, Kind: model.ItemDocument}},
		"a document asked for as a folder": {key: model.ItemKey{TenantID: acmeID, ID: budget, Kind: model.ItemFolder}},
		"through another tenant":           {key: model.ItemKey{TenantID: globexID, ID: finance, Kind: model.ItemFolder}},
		"the hidden root":                  {key: model.ItemKey{TenantID: acmeID, ID: acmeRoot, Kind: model.ItemFolder}},
		"deleted":                          {key: model.ItemKey{TenantID: acmeID, ID: design, Kind: model.ItemFolder}},
		"unknown":                          {key: model.ItemKey{TenantID: acmeID, ID: noItem, Kind: model.ItemFolder}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := repository.FindItem(context.Background(), tc.key)

			if diff := cmp.Diff(tc.want, got, cmpopts.IgnoreFields(model.Item{}, "CreatedAt", "UpdatedAt")); diff != "" || err != nil {
				t.Errorf("FindItem (-want +got):\n%s\nerror = %v", diff, err)
			}
		})
	}
}
