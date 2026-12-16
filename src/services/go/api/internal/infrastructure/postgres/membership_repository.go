package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
)

// MembershipRepository implements gateway.MembershipStore.
type MembershipRepository struct {
	db querier
}

var _ gateway.MembershipStore = (*MembershipRepository)(nil)

// NewMembershipRepository returns a repository on the pool.
func NewMembershipRepository(pool *pgxpool.Pool) *MembershipRepository {
	return &MembershipRepository{db: pool}
}

// ListMembers implements gateway.MembershipRepository (db-design.md Q6). OFFSET 0
// keeps the planner on the tenant's members.
func (r *MembershipRepository) ListMembers(ctx context.Context, params model.ListMembersParams) ([]model.Member, error) {
	rows, err := r.db.Query(ctx, "SELECT u.id, u.username, u.display_name, u.status, m.role FROM tenant_memberships m "+
		"CROSS JOIN LATERAL (SELECT id, username, display_name, status FROM users WHERE id = m.user_id OFFSET 0) u "+
		"WHERE m.tenant_id = $1 AND lower(u.username) > lower($2) ORDER BY lower(u.username) LIMIT $3",
		params.TenantID, params.AfterUsername, params.Limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanMember)
}

func scanMember(row pgx.CollectableRow) (model.Member, error) {
	var m model.Member
	var status, role string
	err := row.Scan(&m.UserID, &m.Username, &m.DisplayName, &status, &role)
	m.UserStatus, m.Role = model.UserStatus(status), model.Role(role)
	return m, err
}

// FindMember implements gateway.MembershipStore.
func (r *MembershipRepository) FindMember(ctx context.Context, key model.MembershipKey) (*model.Member, error) {
	rows, err := r.db.Query(ctx, "SELECT u.id, u.username, u.display_name, u.status, m.role "+
		"FROM tenant_memberships m JOIN users u ON u.id = m.user_id WHERE m.tenant_id = $1 AND m.user_id = $2",
		key.TenantID, key.UserID)
	if err != nil {
		return nil, err
	}
	member, err := pgx.CollectExactlyOneRow(rows, scanMember)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &member, nil
}

// CountActiveAdmins implements gateway.MembershipStore (db-design.md Q11).
func (r *MembershipRepository) CountActiveAdmins(ctx context.Context, tenantID string) (int, error) {
	var n int
	err := r.db.QueryRow(ctx, "SELECT count(*) FROM tenant_memberships m JOIN users u ON u.id = m.user_id "+
		"WHERE m.tenant_id = $1 AND m.role = 'tenant_admin' AND u.status = 'active'", tenantID).Scan(&n)
	return n, err
}

// AddMember implements gateway.MembershipStore (db-design.md Q15).
func (r *MembershipRepository) AddMember(ctx context.Context, m model.Membership) (bool, error) {
	tag, err := r.db.Exec(ctx, "INSERT INTO tenant_memberships (tenant_id, user_id, role) VALUES ($1, $2, $3) "+
		"ON CONFLICT (tenant_id, user_id) DO NOTHING", m.TenantID, m.UserID, string(m.Role))
	return tag.RowsAffected() == 1, err
}

// SetRole implements gateway.MembershipStore (db-design.md Q15).
func (r *MembershipRepository) SetRole(ctx context.Context, m model.Membership) error {
	_, err := r.db.Exec(ctx, "UPDATE tenant_memberships SET role = $3, tenant_role_id = NULL, updated_at = now() "+
		"WHERE tenant_id = $1 AND user_id = $2", m.TenantID, m.UserID, string(m.Role))
	return err
}

// RemoveMember implements gateway.MembershipStore.
func (r *MembershipRepository) RemoveMember(ctx context.Context, key model.MembershipKey) error {
	_, err := r.db.Exec(ctx, "DELETE FROM tenant_memberships WHERE tenant_id = $1 AND user_id = $2", key.TenantID, key.UserID)
	return err
}
