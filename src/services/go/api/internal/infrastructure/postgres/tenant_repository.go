package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
)

// Both use tenants_name_idx. Postgres folds the case of the cursor, so it is
// compared as the index orders.
const (
	listTenants = "SELECT id, name, status, created_at FROM tenants " +
		"WHERE deleted_at IS NULL AND (lower(name), id) > (lower($1), $2) " +
		"ORDER BY lower(name), id LIMIT $3"
	listTenantsOfStatus = "SELECT id, name, status, created_at FROM tenants " +
		"WHERE deleted_at IS NULL AND (lower(name), id) > (lower($1), $2) AND status = $4 " +
		"ORDER BY lower(name), id LIMIT $3"
)

// TenantRepository implements gateway.TenantRepository.
type TenantRepository struct {
	pool *pgxpool.Pool
}

var _ gateway.TenantRepository = (*TenantRepository)(nil)

// NewTenantRepository returns a repository on the pool.
func NewTenantRepository(pool *pgxpool.Pool) *TenantRepository {
	return &TenantRepository{pool: pool}
}

// ListTenants implements gateway.TenantRepository (db-design.md Q3).
func (r *TenantRepository) ListTenants(ctx context.Context, params model.ListTenantsParams) ([]model.Tenant, error) {
	after := params.After.ID
	if after == "" {
		after = noID
	}
	query, args := listTenants, []any{params.After.Name, after, params.Limit}
	if params.Status != "" {
		query, args = listTenantsOfStatus, append(args, string(params.Status))
	}
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.Tenant, error) {
		var t model.Tenant
		var status string
		err := row.Scan(&t.ID, &t.Name, &status, &t.CreatedAt)
		t.Status = model.TenantStatus(status)
		return t, err
	})
}

// CountMembers implements gateway.TenantRepository (db-design.md Q4).
func (r *TenantRepository) CountMembers(ctx context.Context, tenantIDs []string) (map[string]model.MemberCounts, error) {
	rows, err := r.pool.Query(ctx, "SELECT tenant_id, count(*), count(*) FILTER (WHERE role = 'tenant_admin') "+
		"FROM tenant_memberships WHERE tenant_id = ANY($1) GROUP BY tenant_id", tenantIDs)
	if err != nil {
		return nil, err
	}
	counts := make(map[string]model.MemberCounts, len(tenantIDs))
	var id string
	var c model.MemberCounts
	if _, err := pgx.ForEachRow(rows, []any{&id, &c.Members, &c.Admins}, func() error {
		counts[id] = c
		return nil
	}); err != nil {
		return nil, err
	}
	return counts, nil
}

// FindTenant implements gateway.TenantRepository (db-design.md Q5).
func (r *TenantRepository) FindTenant(ctx context.Context, tenantID string) (*model.Tenant, error) {
	var t model.Tenant
	var status string
	err := r.pool.QueryRow(ctx, "SELECT id, name, status, created_at FROM tenants WHERE id = $1 AND deleted_at IS NULL", tenantID).
		Scan(&t.ID, &t.Name, &status, &t.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	t.Status = model.TenantStatus(status)
	return &t, nil
}

// AssistantEnabled implements gateway.TenantRepository (db-design.md Q5).
func (r *TenantRepository) AssistantEnabled(ctx context.Context, tenantID string) (bool, error) {
	var enabled bool
	err := r.pool.QueryRow(ctx, "SELECT enabled FROM tenant_features WHERE tenant_id = $1 AND feature = 'assistant'", tenantID).
		Scan(&enabled)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return enabled, err
}
