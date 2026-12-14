package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/vuhn/harness-engineering-demo/api/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/domain/model"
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
		return nil, unavailable("list platform admins", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, unavailable("list platform admins", err)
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
		return nil, unavailable("list tenants", err)
	}
	tenants, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (t model.TenantAccess, err error) {
		return t, row.Scan(&t.TenantID, &t.Status, &t.AssistantOn)
	})
	if err != nil {
		return nil, unavailable("list tenants", err)
	}
	return tenants, nil
}

func (r accessRecordRepository) ListMemberships(ctx context.Context, after model.MembershipKey, limit int) ([]model.Membership, error) {
	rows, err := r.tx.Query(ctx,
		`SELECT m.tenant_id::text, m.user_id::text, m.role FROM tenant_memberships m
		WHERE (m.tenant_id, m.user_id) > ($1, $2) ORDER BY m.tenant_id, m.user_id LIMIT $3`,
		idOrFirst(after.TenantID), idOrFirst(after.UserID), limit)
	if err != nil {
		return nil, unavailable("list memberships", err)
	}
	memberships, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (m model.Membership, err error) {
		return m, row.Scan(&m.TenantID, &m.UserID, &m.Role)
	})
	if err != nil {
		return nil, unavailable("list memberships", err)
	}
	return memberships, nil
}

func idOrFirst(id string) string {
	if id == "" {
		return noID
	}
	return id
}
