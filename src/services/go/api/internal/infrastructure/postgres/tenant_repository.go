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
	db querier
}

var _ gateway.TenantStore = (*TenantRepository)(nil)

// NewTenantRepository returns a repository on the pool.
func NewTenantRepository(pool *pgxpool.Pool) *TenantRepository {
	return &TenantRepository{db: pool}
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
	rows, err := r.db.Query(ctx, query, args...)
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

// ListActiveTenantsOfUser implements gateway.TenantRepository. It reads the
// user's memberships by tenant_memberships_user_idx: a user has few.
func (r *TenantRepository) ListActiveTenantsOfUser(ctx context.Context, params model.ListUserTenantsParams) ([]model.UserMembership, error) {
	after := params.After.ID
	if after == "" {
		after = noID
	}
	rows, err := r.db.Query(ctx, "SELECT t.id, t.name, t.status, m.role "+
		"FROM tenant_memberships m JOIN tenants t ON t.id = m.tenant_id "+
		"WHERE m.user_id = $1 AND t.status = 'active' AND (lower(t.name), t.id) > (lower($2), $3) "+
		"ORDER BY lower(t.name), t.id LIMIT $4", params.UserID, params.After.Name, after, params.Limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanUserMembership)
}

// CountMembers implements gateway.TenantRepository (db-design.md Q4).
func (r *TenantRepository) CountMembers(ctx context.Context, tenantIDs []string) (map[string]model.MemberCounts, error) {
	rows, err := r.db.Query(ctx, "SELECT tenant_id, count(*), count(*) FILTER (WHERE role = 'tenant_admin') "+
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
	err := r.db.QueryRow(ctx, "SELECT id, name, status, created_at FROM tenants WHERE id = $1 AND deleted_at IS NULL", tenantID).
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
	err := r.db.QueryRow(ctx, "SELECT enabled FROM tenant_features WHERE tenant_id = $1 AND feature = 'assistant'", tenantID).
		Scan(&enabled)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return enabled, err
}

// CreateTenant implements gateway.TenantStore (db-design.md Q14). Its inserts
// belong to one unit of work.
func (r *TenantRepository) CreateTenant(ctx context.Context, params model.CreateTenantParams) (*model.Tenant, error) {
	tenantID, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	rootID, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	t := model.Tenant{ID: tenantID.String(), Name: params.Name, Status: model.TenantActive}
	if err := r.db.QueryRow(ctx, "INSERT INTO tenants (id, name) VALUES ($1, $2) RETURNING created_at", t.ID, t.Name).
		Scan(&t.CreatedAt); err != nil {
		return nil, err
	}
	if _, err := r.db.Exec(ctx, "INSERT INTO document_items (tenant_id, id, kind, name, created_by) VALUES ($1, $2, 'root', 'root', $3)",
		t.ID, rootID.String(), params.AdminUserID); err != nil {
		return nil, err
	}
	if _, err := r.db.Exec(ctx, "INSERT INTO document_item_paths (tenant_id, ancestor_id, descendant_id, depth) VALUES ($1, $2, $2, 0)",
		t.ID, rootID.String()); err != nil {
		return nil, err
	}
	if _, err := r.db.Exec(ctx, "INSERT INTO tenant_memberships (tenant_id, user_id, role) VALUES ($1, $2, 'tenant_admin')",
		t.ID, params.AdminUserID); err != nil {
		return nil, err
	}
	return &t, nil
}

// RenameTenant implements gateway.TenantRepository (db-design.md Q15).
func (r *TenantRepository) RenameTenant(ctx context.Context, tenantID, name string) (*model.Tenant, error) {
	var t model.Tenant
	var status string
	err := r.db.QueryRow(ctx, "UPDATE tenants SET name = $2, updated_at = now() WHERE id = $1 AND deleted_at IS NULL "+
		"RETURNING id, name, status, created_at", tenantID, name).Scan(&t.ID, &t.Name, &status, &t.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	t.Status = model.TenantStatus(status)
	return &t, nil
}

// SetAssistant implements gateway.TenantStore (db-design.md Q15).
func (r *TenantRepository) SetAssistant(ctx context.Context, params model.SetAssistantParams) error {
	_, err := r.db.Exec(ctx, "INSERT INTO tenant_features (tenant_id, feature, enabled, updated_by) VALUES ($1, 'assistant', $2, $3) "+
		"ON CONFLICT (tenant_id, feature) DO UPDATE SET enabled = excluded.enabled, updated_by = excluded.updated_by, updated_at = now()",
		params.TenantID, params.Enabled, params.ActorID)
	return err
}

// SetStatus implements gateway.TenantStore (db-design.md Q15). No row is removed.
func (r *TenantRepository) SetStatus(ctx context.Context, tenantID string, status model.TenantStatus) error {
	_, err := r.db.Exec(ctx, "UPDATE tenants SET status = $2::text, updated_at = now(), "+
		"deleted_at = CASE WHEN $2::text = 'deleted' THEN now() END WHERE id = $1", tenantID, string(status))
	return err
}
