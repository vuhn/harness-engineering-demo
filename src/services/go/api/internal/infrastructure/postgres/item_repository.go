package postgres

import (
	"context"
	"errors"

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

var _ gateway.ItemRepository = (*ItemRepository)(nil)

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
	folderID := params.FolderID
	if folderID == "" {
		rootID, err := r.rootID(ctx, params.TenantID)
		if err != nil {
			return nil, err
		}
		folderID = rootID
	}
	rows, err := r.db.Query(ctx, listItems, params.TenantID, folderID, params.OwnerID,
		params.After.Kind == model.ItemDocument, params.After.Name, idOrFirst(params.After.ID), params.Limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanItem)
}

// rootID returns the hidden root. Every tenant has one.
func (r *ItemRepository) rootID(ctx context.Context, tenantID string) (string, error) {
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
