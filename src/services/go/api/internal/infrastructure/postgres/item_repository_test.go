package postgres_test

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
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

func TestIntegrationRenameItem(t *testing.T) {
	type renameCase struct {
		key  model.ItemKey
		want *model.Item
	}
	pool := newItemDatabase(t)
	execute(t, pool, "UPDATE document_items SET deleted_at = now() WHERE id = $1", design)
	repository := postgres.NewItemRepository(pool)
	tests := map[string]renameCase{
		"a folder": {key: model.ItemKey{TenantID: acmeID, ID: finance, Kind: model.ItemFolder},
			want: &model.Item{ID: finance, TenantID: acmeID, Kind: model.ItemFolder, Name: "Reports", OwnerID: itemsAlice, OwnerName: "Alice"}},
		"of another kind":        {key: model.ItemKey{TenantID: acmeID, ID: budget, Kind: model.ItemFolder}},
		"through another tenant": {key: model.ItemKey{TenantID: globexID, ID: reports, Kind: model.ItemFolder}},
		"the hidden root":        {key: model.ItemKey{TenantID: acmeID, ID: acmeRoot, Kind: model.ItemFolder}},
		"deleted":                {key: model.ItemKey{TenantID: acmeID, ID: design, Kind: model.ItemFolder}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := repository.RenameItem(context.Background(), tc.key, "Reports") // names may repeat

			if diff := cmp.Diff(tc.want, got, cmpopts.IgnoreFields(model.Item{}, "CreatedAt", "UpdatedAt")); diff != "" || err != nil {
				t.Errorf("RenameItem (-want +got):\n%s\nerror = %v", diff, err)
			}
		})
	}
	var changed int
	if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM document_items WHERE updated_at > created_at").Scan(&changed); err != nil || changed != 1 {
		t.Errorf("changed items = %d, %v, want 1", changed, err)
	}
}

// paths are the rows above an item, as "<ancestor> <depth>".
func paths(t *testing.T, pool *pgxpool.Pool, itemID string) []string {
	t.Helper()
	rows, err := pool.Query(context.Background(), "SELECT i.name || ' ' || p.depth FROM document_item_paths p "+
		"JOIN document_items i ON i.tenant_id = p.tenant_id AND i.id = p.ancestor_id WHERE p.descendant_id = $1 ORDER BY p.depth", itemID)
	if err != nil {
		t.Fatal(err)
	}
	got, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// change runs fn on the items in one unit of work that locks Acme.
func change(t *testing.T, pool *pgxpool.Pool, fn func(ctx context.Context, items gateway.ItemStore) error) {
	t.Helper()
	err := postgres.NewUnitOfWork(pool).Do(context.Background(), model.Locks{Access: model.AccessLockShared, TenantID: acmeID},
		func(ctx context.Context, repos gateway.Repositories) error { return fn(ctx, repos.Items) })
	if err != nil {
		t.Fatal(err)
	}
}

func TestIntegrationCreateFolderInStore(t *testing.T) {
	type createCase struct {
		parentID  string
		wantPaths []string
		wantPlace model.ItemPlace
	}
	pool := newItemDatabase(t)
	tests := map[string]createCase{
		"at the top level": {wantPaths: []string{"New 0", "root 1"}, wantPlace: model.ItemPlace{Level: 1}},
		"in a folder": {parentID: reports, wantPaths: []string{"New 0", "Reports 1", "Finance 2", "root 3"},
			wantPlace: model.ItemPlace{ParentID: reports, Level: 3}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var folder *model.Item
			var place *model.ItemPlace
			change(t, pool, func(ctx context.Context, items gateway.ItemStore) (err error) {
				folder, err = items.CreateFolder(ctx, model.CreateFolderParams{TenantID: acmeID, ParentID: tc.parentID, Name: "New", OwnerID: itemsAlice})
				if err != nil {
					return err
				}
				place, err = items.FindPlace(ctx, acmeID, folder.ID)
				return err
			})

			want := &model.Item{TenantID: acmeID, Kind: model.ItemFolder, Name: "New", OwnerID: itemsAlice, OwnerName: "Alice"}
			if diff := cmp.Diff(want, folder, cmpopts.IgnoreFields(model.Item{}, "ID", "CreatedAt", "UpdatedAt")); diff != "" {
				t.Errorf("CreateFolder (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(tc.wantPaths, paths(t, pool, folder.ID)); diff != "" || *place != tc.wantPlace {
				t.Errorf("place = %+v, want %+v, paths (-want +got):\n%s", *place, tc.wantPlace, diff)
			}
		})
	}
}

func TestIntegrationMoveItem(t *testing.T) {
	type moveCase struct {
		itemID        string
		destinationID string
		// checkID is an item inside the moved one
		checkID   string
		wantPaths []string
		wantPlace model.ItemPlace
	}
	const inReports = seededItem + "f0" // q1-summary.pdf in Finance / Reports
	tests := map[string]moveCase{
		"a subtree into a deeper folder": {itemID: finance, destinationID: design, checkID: inReports,
			wantPaths: []string{"q1-summary.pdf 0", "Reports 1", "Finance 2", "Design 3", "Engineering 4", "root 5"},
			wantPlace: model.ItemPlace{ParentID: design, Level: 3, Height: 2}},
		"a folder to the top level": {itemID: reports, checkID: inReports,
			wantPaths: []string{"q1-summary.pdf 0", "Reports 1", "root 2"}, wantPlace: model.ItemPlace{Level: 1, Height: 1}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			pool := newItemDatabase(t)
			var moved *model.Item
			var place *model.ItemPlace
			change(t, pool, func(ctx context.Context, items gateway.ItemStore) (err error) {
				moved, err = items.MoveItem(ctx, model.MoveItemParams{TenantID: acmeID, ItemID: tc.itemID, DestinationID: tc.destinationID})
				if err != nil {
					return err
				}
				place, err = items.FindPlace(ctx, acmeID, tc.itemID)
				return err
			})

			if diff := cmp.Diff(tc.wantPaths, paths(t, pool, tc.checkID)); diff != "" || moved.ID != tc.itemID || *place != tc.wantPlace {
				t.Errorf("place = %+v, want %+v, paths (-want +got):\n%s", *place, tc.wantPlace, diff)
			}
			if !moved.UpdatedAt.After(moved.CreatedAt) {
				t.Errorf("updated at %v, created at %v", moved.UpdatedAt, moved.CreatedAt)
			}
		})
	}
}

func TestIntegrationIsInside(t *testing.T) {
	type insideCase struct {
		tenantID, itemID, folderID string
		want                       bool
	}
	pool := newItemDatabase(t)
	tests := map[string]insideCase{
		"the folder itself":      {tenantID: acmeID, itemID: finance, folderID: finance, want: true},
		"below it":               {tenantID: acmeID, itemID: seededItem + "f0", folderID: finance, want: true},
		"above it":               {tenantID: acmeID, itemID: finance, folderID: reports},
		"beside it":              {tenantID: acmeID, itemID: engineering, folderID: finance},
		"through another tenant": {tenantID: globexID, itemID: reports, folderID: finance},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var got bool
			change(t, pool, func(ctx context.Context, items gateway.ItemStore) (err error) {
				got, err = items.IsInside(ctx, tc.tenantID, tc.itemID, tc.folderID)
				return err
			})
			if got != tc.want {
				t.Errorf("IsInside = %v, want %v", got, tc.want)
			}
		})
	}
}

// Another tenant's item is neither touched nor deleted.
func TestIntegrationChangesStayInTheTenant(t *testing.T) {
	pool := newItemDatabase(t)

	change(t, pool, func(ctx context.Context, items gateway.ItemStore) error {
		moved, err := items.MoveItem(ctx, model.MoveItemParams{TenantID: globexID, ItemID: reports})
		if moved != nil {
			t.Errorf("MoveItem through another tenant = %+v, want nil", moved)
		}
		if err != nil {
			return err
		}
		return items.DeleteItem(ctx, globexID, reports)
	})

	var changed int
	if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM document_items WHERE deleted_at IS NOT NULL OR updated_at > created_at").
		Scan(&changed); err != nil || changed != 0 {
		t.Errorf("changed items = %d, %v, want 0", changed, err)
	}
	if diff := cmp.Diff([]string{"Reports 0", "Finance 1", "root 2"}, paths(t, pool, reports)); diff != "" {
		t.Errorf("paths (-want +got):\n%s", diff)
	}
}

// Everything below goes, nothing beside it, and what was deleted before keeps
// its time.
func TestIntegrationDeleteItem(t *testing.T) {
	pool := newItemDatabase(t)
	execute(t, pool, "UPDATE document_items SET deleted_at = '2020-01-01' WHERE id = $1", budget)

	change(t, pool, func(ctx context.Context, items gateway.ItemStore) error {
		return items.DeleteItem(ctx, acmeID, finance)
	})

	rows, err := pool.Query(context.Background(), "SELECT name FROM document_items WHERE deleted_at > '2021-01-01' ORDER BY name")
	if err != nil {
		t.Fatal(err)
	}
	got, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if diff := cmp.Diff([]string{"Finance", "invoices.txt", "q1-summary.pdf", "q2-summary.pdf", "Reports"}, got); diff != "" || err != nil {
		t.Errorf("deleted (-want +got):\n%s\nerror = %v", diff, err)
	}
}
