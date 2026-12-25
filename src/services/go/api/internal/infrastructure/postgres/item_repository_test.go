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

func names(items []model.Item) []string {
	var got []string
	for _, i := range items {
		got = append(got, i.Name)
	}
	return got
}

func TestIntegrationListItems(t *testing.T) {
	type listCase struct {
		params model.ListItemsParams
		want   []string
	}
	pool := newItemDatabase(t)
	// two folders of one name sort by ID; one of another owner, one deleted, one deeper
	folder := func(id, name, owner, parent string) {
		execute(t, pool, "INSERT INTO document_items (tenant_id, id, kind, name, created_by) VALUES ($1, $2, 'folder', $3, $4)", acmeID, id, name, owner)
		execute(t, pool, "INSERT INTO document_item_paths SELECT tenant_id, ancestor_id, $3, depth + 1 FROM document_item_paths "+
			"WHERE tenant_id = $1 AND descendant_id = $2 UNION ALL SELECT $1::uuid, $3::uuid, $3::uuid, 0", acmeID, parent, id)
	}
	const twin1, twin2 = "00000004-0000-4000-8000-0000000000a1", "00000004-0000-4000-8000-0000000000a2"
	folder(twin2, "zz twin", itemsAlice, finance)
	folder(twin1, "zz twin", itemsAlice, finance)
	folder("00000004-0000-4000-8000-0000000000a3", "of bob", itemsBob, finance)
	folder("00000004-0000-4000-8000-0000000000a4", "gone", itemsAlice, finance)
	folder("00000004-0000-4000-8000-0000000000a5", "deeper", itemsAlice, twin1)
	execute(t, pool, "UPDATE document_items SET deleted_at = now() WHERE name = 'gone'")
	repository := postgres.NewItemRepository(pool)

	inFinance := func(after model.ItemCursor, limit int) model.ListItemsParams {
		return model.ListItemsParams{TenantID: acmeID, FolderID: finance, OwnerID: itemsAlice, After: after, Limit: limit}
	}
	tests := map[string]listCase{
		"folders first, then documents, by name": {params: inFinance(model.ItemCursor{}, 10),
			want: []string{"Reports", "zz twin", "zz twin", "budget.pdf", "invoices.txt"}},
		"the limit": {params: inFinance(model.ItemCursor{}, 2), want: []string{"Reports", "zz twin"}},
		"after a folder, between equal names": {params: inFinance(model.ItemCursor{Kind: model.ItemFolder, Name: "zz twin", ID: twin1}, 2),
			want: []string{"zz twin", "budget.pdf"}},
		"after a document": {params: inFinance(model.ItemCursor{Kind: model.ItemDocument, Name: "budget.pdf", ID: budget}, 10),
			want: []string{"invoices.txt"}},
		"only the owner's":                {params: model.ListItemsParams{TenantID: acmeID, FolderID: finance, OwnerID: itemsBob, Limit: 10}, want: []string{"of bob"}},
		"the top level":                   {params: model.ListItemsParams{TenantID: acmeID, OwnerID: itemsBob, Limit: 10}, want: []string{"Engineering"}},
		"a folder through another tenant": {params: model.ListItemsParams{TenantID: globexID, FolderID: finance, OwnerID: itemsAlice, Limit: 10}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := repository.ListItems(context.Background(), tc.params)

			if diff := cmp.Diff(tc.want, names(got)); diff != "" || err != nil {
				t.Errorf("ListItems (-want +got):\n%s\nerror = %v", diff, err)
			}
		})
	}
}

func TestIntegrationListAncestors(t *testing.T) {
	type ancestorCase struct {
		tenantID string
		itemID   string
		want     []string
	}
	const inReports = seededItem + "f0" // the document q1-summary.pdf in Finance / Reports
	repository := postgres.NewItemRepository(newItemDatabase(t))
	tests := map[string]ancestorCase{
		"the top one first, without the root": {tenantID: acmeID, itemID: inReports, want: []string{"Finance", "Reports"}},
		"a top-level folder has none":         {tenantID: acmeID, itemID: finance},
		"through another tenant":              {tenantID: globexID, itemID: inReports},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := repository.ListAncestors(context.Background(), tc.tenantID, tc.itemID)

			if diff := cmp.Diff(tc.want, names(got)); diff != "" || err != nil {
				t.Errorf("ListAncestors (-want +got):\n%s\nerror = %v", diff, err)
			}
		})
	}
}
