package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
)

// A document is stored with the kind "file".
const storedDocument = "file"

func storedKind(kind model.ItemKind) string {
	if kind == model.ItemDocument {
		return storedDocument
	}
	return string(kind)
}

func itemKind(stored string) model.ItemKind {
	if stored == storedDocument {
		return model.ItemDocument
	}
	return model.ItemKind(stored)
}

// itemColumns are what scanItem reads, of the item i and its owner u.
const itemColumns = "i.id, i.tenant_id, i.kind, i.name, COALESCE(i.content_type, ''), COALESCE(i.size_bytes, 0), " +
	"i.created_by, u.display_name, i.created_at, i.updated_at"

func scanItem(row pgx.CollectableRow) (model.Item, error) {
	var i model.Item
	var kind string
	err := row.Scan(&i.ID, &i.TenantID, &kind, &i.Name, &i.ContentType, &i.SizeBytes, &i.OwnerID, &i.OwnerName, &i.CreatedAt, &i.UpdatedAt)
	i.Kind = itemKind(kind)
	return i, err
}

// ItemRepository implements gateway.ItemRepository.
type ItemRepository struct {
	db querier
}

var _ gateway.ItemStore = (*ItemRepository)(nil)

// NewItemRepository returns a repository on the pool.
func NewItemRepository(pool *pgxpool.Pool) *ItemRepository {
	return &ItemRepository{db: pool}
}

// FindItem implements gateway.ItemRepository. The kind leaves out the root.
func (r *ItemRepository) FindItem(ctx context.Context, key model.ItemKey) (*model.Item, error) {
	return r.one(ctx, "SELECT "+itemColumns+" FROM document_items i JOIN users u ON u.id = i.created_by "+
		"WHERE i.tenant_id = $1 AND i.id = $2 AND i.kind = $3 AND i.deleted_at IS NULL",
		key.TenantID, key.ID, storedKind(key.Kind))
}

// listItems reads the children of $2 by document_item_paths_children_idx and
// sorts them.
const listItems = "SELECT " + itemColumns + " FROM document_item_paths p " +
	"JOIN document_items i ON i.tenant_id = p.tenant_id AND i.id = p.descendant_id JOIN users u ON u.id = i.created_by " +
	"WHERE p.tenant_id = $1 AND p.ancestor_id = $2 AND p.depth = 1 AND i.deleted_at IS NULL AND i.created_by = $3 " +
	"AND (i.kind <> 'folder', i.name, i.id) > ($4, $5, $6) " +
	"ORDER BY i.kind <> 'folder', i.name, i.id LIMIT $7"

// ListItems implements gateway.ItemRepository.
func (r *ItemRepository) ListItems(ctx context.Context, params model.ListItemsParams) ([]model.Item, error) {
	folderID, err := r.folderOrRoot(ctx, params.TenantID, params.FolderID)
	if err != nil {
		return nil, err
	}
	rows, err := r.db.Query(ctx, listItems, params.TenantID, folderID, params.OwnerID,
		params.After.Kind == model.ItemDocument, params.After.Name, idOrFirst(params.After.ID), params.Limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanItem)
}

// folderOrRoot returns the folder, or the hidden root for an empty ID. Every
// tenant has one.
func (r *ItemRepository) folderOrRoot(ctx context.Context, tenantID, folderID string) (string, error) {
	if folderID != "" {
		return folderID, nil
	}
	var id string
	err := r.db.QueryRow(ctx, "SELECT id FROM document_items WHERE tenant_id = $1 AND kind = 'root'", tenantID).Scan(&id)
	return id, err
}

// ListAncestors implements gateway.ItemRepository.
func (r *ItemRepository) ListAncestors(ctx context.Context, tenantID, itemID string) ([]model.Item, error) {
	rows, err := r.db.Query(ctx, "SELECT "+itemColumns+" FROM document_item_paths p "+
		"JOIN document_items i ON i.tenant_id = p.tenant_id AND i.id = p.ancestor_id JOIN users u ON u.id = i.created_by "+
		"WHERE p.tenant_id = $1 AND p.descendant_id = $2 AND p.depth > 0 AND i.kind = 'folder' AND i.deleted_at IS NULL "+
		"ORDER BY p.depth DESC", tenantID, itemID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanItem)
}

// RenameItem implements gateway.ItemRepository. A delete that runs at the same
// time wins: the condition is read again after its row lock.
func (r *ItemRepository) RenameItem(ctx context.Context, key model.ItemKey, name string) (*model.Item, error) {
	return r.one(ctx, "WITH i AS (UPDATE document_items SET name = $4, updated_at = now() "+
		"WHERE tenant_id = $1 AND id = $2 AND kind = $3 AND deleted_at IS NULL RETURNING *) "+
		"SELECT "+itemColumns+" FROM i JOIN users u ON u.id = i.created_by",
		key.TenantID, key.ID, storedKind(key.Kind), name)
}

// FindPlace implements gateway.ItemStore. The hidden root is above every item,
// so the longest path up is the level; it is no folder, so a top-level item has
// no parent.
func (r *ItemRepository) FindPlace(ctx context.Context, tenantID, itemID string) (*model.ItemPlace, error) {
	var place model.ItemPlace
	err := r.db.QueryRow(ctx, "SELECT "+
		"(SELECT max(depth) FROM document_item_paths WHERE tenant_id = $1 AND descendant_id = $2), "+
		"(SELECT max(depth) FROM document_item_paths WHERE tenant_id = $1 AND ancestor_id = $2), "+
		"COALESCE((SELECT i.id::text FROM document_item_paths p JOIN document_items i ON i.tenant_id = p.tenant_id AND i.id = p.ancestor_id "+
		"WHERE p.tenant_id = $1 AND p.descendant_id = $2 AND p.depth = 1 AND i.kind = 'folder'), '')",
		tenantID, itemID).Scan(&place.Level, &place.Height, &place.ParentID)
	if err != nil {
		return nil, err
	}
	return &place, nil
}

// CreateFolder implements gateway.ItemStore. Its inserts belong to one unit of
// work.
func (r *ItemRepository) CreateFolder(ctx context.Context, params model.CreateFolderParams) (*model.Item, error) {
	parentID, err := r.folderOrRoot(ctx, params.TenantID, params.ParentID)
	if err != nil {
		return nil, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	folder, err := r.one(ctx, "WITH i AS (INSERT INTO document_items (tenant_id, id, kind, name, created_by) "+
		"VALUES ($1, $2, 'folder', $3, $4) RETURNING *) SELECT "+itemColumns+" FROM i JOIN users u ON u.id = i.created_by",
		params.TenantID, id.String(), params.Name, params.OwnerID)
	if err != nil {
		return nil, err
	}
	// one row for itself and one for each item above
	if _, err := r.db.Exec(ctx, "INSERT INTO document_item_paths (tenant_id, ancestor_id, descendant_id, depth) "+
		"SELECT tenant_id, ancestor_id, $2::uuid, depth + 1 FROM document_item_paths WHERE tenant_id = $1 AND descendant_id = $3 "+
		"UNION ALL SELECT $1::uuid, $2::uuid, $2::uuid, 0", params.TenantID, id.String(), parentID); err != nil {
		return nil, err
	}
	return folder, nil
}

// IsInside implements gateway.ItemStore. The path of depth 0 is the item itself.
func (r *ItemRepository) IsInside(ctx context.Context, tenantID, itemID, folderID string) (bool, error) {
	var inside bool
	err := r.db.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM document_item_paths "+
		"WHERE tenant_id = $1 AND ancestor_id = $2 AND descendant_id = $3)", tenantID, folderID, itemID).Scan(&inside)
	return inside, err
}

// MoveItem implements gateway.ItemStore. Its statements belong to one unit of
// work: they cut the subtree from what was above it, then attach it.
func (r *ItemRepository) MoveItem(ctx context.Context, params model.MoveItemParams) (*model.Item, error) {
	destinationID, err := r.folderOrRoot(ctx, params.TenantID, params.DestinationID)
	if err != nil {
		return nil, err
	}
	const subtree = "(SELECT descendant_id FROM document_item_paths WHERE tenant_id = $1 AND ancestor_id = $2)"
	if _, err := r.db.Exec(ctx, "DELETE FROM document_item_paths WHERE tenant_id = $1 "+
		"AND descendant_id IN "+subtree+" AND ancestor_id NOT IN "+subtree, params.TenantID, params.ItemID); err != nil {
		return nil, err
	}
	if _, err := r.db.Exec(ctx, "INSERT INTO document_item_paths (tenant_id, ancestor_id, descendant_id, depth) "+
		"SELECT s.tenant_id, a.ancestor_id, s.descendant_id, a.depth + s.depth + 1 "+
		"FROM document_item_paths a CROSS JOIN document_item_paths s "+
		"WHERE a.tenant_id = $1 AND s.tenant_id = $1 AND a.descendant_id = $3 AND s.ancestor_id = $2",
		params.TenantID, params.ItemID, destinationID); err != nil {
		return nil, err
	}
	return r.one(ctx, "WITH i AS (UPDATE document_items SET updated_at = now() "+
		"WHERE tenant_id = $1 AND id = $2 AND deleted_at IS NULL RETURNING *) "+
		"SELECT "+itemColumns+" FROM i JOIN users u ON u.id = i.created_by", params.TenantID, params.ItemID)
}

// DeleteItem implements gateway.ItemStore.
func (r *ItemRepository) DeleteItem(ctx context.Context, tenantID, itemID string) error {
	_, err := r.db.Exec(ctx, "UPDATE document_items i SET deleted_at = now() FROM document_item_paths p "+
		"WHERE p.tenant_id = $1 AND p.ancestor_id = $2 AND i.tenant_id = p.tenant_id AND i.id = p.descendant_id "+
		"AND i.deleted_at IS NULL", tenantID, itemID)
	return err
}

// one returns the item the query finds, or nil.
func (r *ItemRepository) one(ctx context.Context, query string, args ...any) (*model.Item, error) {
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	item, err := pgx.CollectExactlyOneRow(rows, scanItem)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}
