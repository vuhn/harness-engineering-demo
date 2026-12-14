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
		"SELECT user_id::text FROM platform_admins WHERE user_id > $1 ORDER BY user_id LIMIT $2",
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
	tenants, err := pgx.CollectRows(rows, pgx.RowToStructByPos[model.TenantAccess])
	if err != nil {
		return nil, unavailable("list tenants", err)
	}
	return tenants, nil
}

func (r accessRecordRepository) ListMemberships(ctx context.Context, after model.MembershipKey, limit int) ([]model.Membership, error) {
	rows, err := r.tx.Query(ctx,
		`SELECT tenant_id::text, user_id::text, role FROM tenant_memberships
		WHERE (tenant_id, user_id) > ($1, $2) ORDER BY tenant_id, user_id LIMIT $3`,
		idOrFirst(after.TenantID), idOrFirst(after.UserID), limit)
	if err != nil {
		return nil, unavailable("list memberships", err)
	}
	memberships, err := pgx.CollectRows(rows, pgx.RowToStructByPos[model.Membership])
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
