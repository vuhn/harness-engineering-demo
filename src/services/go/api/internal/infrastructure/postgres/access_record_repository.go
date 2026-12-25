package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
)

// noID sorts before every ID, so an empty page key starts at the first row.
const noID = "00000000-0000-0000-0000-000000000000"

// accessRecordRepository reads across tenants: only the operator load uses it.
type accessRecordRepository struct {
	tx pgx.Tx
}

var _ gateway.AccessRecordRepository = accessRecordRepository{}

func (r accessRecordRepository) ListPlatformAdminIDs(ctx context.Context, afterUserID string, limit int) ([]string, error) {
	rows, err := r.tx.Query(ctx,
		// qualified, or ORDER BY would take the text column of the output and lose the key order
		"SELECT a.user_id::text FROM platform_admins a WHERE a.user_id > $1 ORDER BY a.user_id LIMIT $2",
		idOrFirst(afterUserID), limit)
	if err != nil {
		return nil, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	return ids, nil
}

func (r accessRecordRepository) ListTenantAccess(ctx context.Context, afterTenantID string, limit int) ([]model.TenantAccess, error) {
	rows, err := r.tx.Query(ctx,
		`SELECT t.id::text, t.status, COALESCE(f.enabled, false)
		FROM tenants t LEFT JOIN tenant_features f ON f.tenant_id = t.id AND f.feature = 'assistant'
		WHERE t.id > $1 ORDER BY t.id LIMIT $2`,
		idOrFirst(afterTenantID), limit)
	if err != nil {
		return nil, err
	}
	tenants, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (t model.TenantAccess, err error) {
		return t, row.Scan(&t.TenantID, &t.Status, &t.AssistantOn)
	})
	if err != nil {
		return nil, err
	}
	return tenants, nil
}

func (r accessRecordRepository) ListMemberships(ctx context.Context, after model.MembershipKey, limit int) ([]model.Membership, error) {
	rows, err := r.tx.Query(ctx,
		`SELECT m.tenant_id::text, m.user_id::text, m.role FROM tenant_memberships m
		WHERE (m.tenant_id, m.user_id) > ($1, $2) ORDER BY m.tenant_id, m.user_id LIMIT $3`,
		idOrFirst(after.TenantID), idOrFirst(after.UserID), limit)
	if err != nil {
		return nil, err
	}
	memberships, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (m model.Membership, err error) {
		return m, row.Scan(&m.TenantID, &m.UserID, &m.Role)
	})
	if err != nil {
		return nil, err
	}
	return memberships, nil
}

func (r accessRecordRepository) ListItemAccess(ctx context.Context, after model.ItemKey, limit int) ([]model.ItemAccess, error) {
	rows, err := r.tx.Query(ctx,
		// the parent of a top-level item is the root, which is no object
		`SELECT i.tenant_id::text, i.id::text, i.kind, COALESCE(f.id::text, ''), i.created_by::text
		FROM document_items i
		LEFT JOIN document_item_paths p ON p.tenant_id = i.tenant_id AND p.descendant_id = i.id AND p.depth = 1
		LEFT JOIN document_items f ON f.tenant_id = p.tenant_id AND f.id = p.ancestor_id AND f.kind = 'folder'
		WHERE (i.tenant_id, i.id) > ($1, $2) AND i.kind <> 'root' AND i.deleted_at IS NULL
		ORDER BY i.tenant_id, i.id LIMIT $3`,
		idOrFirst(after.TenantID), idOrFirst(after.ID), limit)
	if err != nil {
		return nil, err
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.ItemAccess, error) {
		var i model.ItemAccess
		var kind string
		err := row.Scan(&i.TenantID, &i.ID, &kind, &i.ParentID, &i.OwnerID)
		i.Kind = itemKind(kind)
		return i, err
	})
	if err != nil {
		return nil, err
	}
	return items, nil
}

func idOrFirst(id string) string {
	if id == "" {
		return noID
	}
	return id
}
