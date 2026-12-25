package postgres

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
)

// UserRepository implements gateway.UserRepository.
type UserRepository struct {
	db querier
}

var _ gateway.UserRepository = (*UserRepository)(nil)

// NewUserRepository returns a repository on the pool.
func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: pool}
}

// FindUser implements gateway.UserRepository (db-design.md Q1).
func (r *UserRepository) FindUser(ctx context.Context, username string) (*model.User, error) {
	// Postgres text holds no NUL byte, so no stored username has one.
	if strings.ContainsRune(username, 0) {
		return nil, nil
	}
	var u model.User
	var status string
	err := r.db.QueryRow(ctx, "SELECT id, password_hash, status FROM users WHERE lower(username) = lower($1)", username).
		Scan(&u.ID, &u.PasswordHash, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	u.Status = model.UserStatus(status)
	return &u, nil
}

// FindUserByID implements gateway.UserRepository (db-design.md Q2).
func (r *UserRepository) FindUserByID(ctx context.Context, userID string) (*model.User, error) {
	var u model.User
	var status string
	err := r.db.QueryRow(ctx, "SELECT id, status FROM users WHERE id = $1", userID).Scan(&u.ID, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	u.Status = model.UserStatus(status)
	return &u, nil
}

// likeEscaper makes a search term stand for itself in a LIKE pattern.
var likeEscaper = strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`)

// ListUsers implements gateway.UserRepository (db-design.md Q7, Q8, Q9).
func (r *UserRepository) ListUsers(ctx context.Context, params model.ListUsersParams) ([]model.User, error) {
	query, args := listUsersQuery(params)
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.User, error) {
		var u model.User
		var status string
		err := row.Scan(&u.ID, &u.Username, &u.DisplayName, &status, &u.CreatedAt, &u.PlatformAdmin)
		u.Status = model.UserStatus(status)
		return u, err
	})
}

// listUsersQuery puts the query together from fixed text; only the arguments
// come from the caller.
func listUsersQuery(params model.ListUsersParams) (string, []any) {
	const columns = "SELECT u.id, u.username, u.display_name, u.status, u.created_at, "
	var from string
	switch {
	case params.PlatformAdmin == nil:
		from = columns + "pa.user_id IS NOT NULL FROM users u LEFT JOIN platform_admins pa ON pa.user_id = u.id WHERE "
	case *params.PlatformAdmin:
		// driven from the few admins
		from = columns + "true FROM platform_admins pa JOIN users u ON u.id = pa.user_id WHERE "
	default:
		from = columns + "false FROM users u WHERE NOT EXISTS (SELECT 1 FROM platform_admins pa WHERE pa.user_id = u.id) AND "
	}
	where := "lower(u.username) > lower($1)"
	args := []any{params.AfterUsername, params.Limit}
	if params.Query != "" {
		where += " AND (u.username ILIKE $3 OR u.display_name ILIKE $3)"
		// an unnamed statement, so that it is planned with the term: a cached
		// generic plan would not use the trigram index for a rare one
		args = append([]any{pgx.QueryExecModeExec}, append(args, "%"+likeEscaper.Replace(params.Query)+"%")...)
	}
	return from + where + " ORDER BY lower(u.username) LIMIT $2", args
}

// FindUserProfile implements gateway.UserRepository (db-design.md Q10).
func (r *UserRepository) FindUserProfile(ctx context.Context, userID string) (*model.User, error) {
	var u model.User
	var status string
	err := r.db.QueryRow(ctx, "SELECT u.id, u.username, u.display_name, u.status, u.created_at, pa.user_id IS NOT NULL "+
		"FROM users u LEFT JOIN platform_admins pa ON pa.user_id = u.id WHERE u.id = $1", userID).
		Scan(&u.ID, &u.Username, &u.DisplayName, &status, &u.CreatedAt, &u.PlatformAdmin)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	u.Status = model.UserStatus(status)
	return &u, nil
}

// ListUserMemberships implements gateway.UserRepository (db-design.md Q10).
func (r *UserRepository) ListUserMemberships(ctx context.Context, userID string) ([]model.UserMembership, error) {
	rows, err := r.db.Query(ctx, "SELECT t.id, t.name, t.status, m.role "+
		"FROM tenant_memberships m JOIN tenants t ON t.id = m.tenant_id "+
		"WHERE m.user_id = $1 AND t.deleted_at IS NULL ORDER BY lower(t.name), t.id", userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanUserMembership)
}

func scanUserMembership(row pgx.CollectableRow) (model.UserMembership, error) {
	var m model.UserMembership
	var status, role string
	err := row.Scan(&m.TenantID, &m.TenantName, &status, &role)
	m.TenantStatus, m.Role = model.TenantStatus(status), model.Role(role)
	return m, err
}

// CreateUser implements gateway.UserRepository (db-design.md Q15). One
// statement under users_username_key, so that of two requests for a name only
// one writes.
func (r *UserRepository) CreateUser(ctx context.Context, params model.CreateUserParams) (*model.User, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	var u model.User
	var status string
	err = r.db.QueryRow(ctx, "INSERT INTO users (id, username, display_name, password_hash) VALUES ($1, $2, $3, $4) "+
		"ON CONFLICT ((lower(username))) DO NOTHING RETURNING id, username, display_name, status, created_at",
		id.String(), params.Username, params.DisplayName, params.PasswordHash).
		Scan(&u.ID, &u.Username, &u.DisplayName, &status, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	u.Status = model.UserStatus(status)
	return &u, nil
}

// RenameUser implements gateway.UserRepository (db-design.md Q15).
func (r *UserRepository) RenameUser(ctx context.Context, userID, displayName string) (*model.User, error) {
	var u model.User
	var status string
	err := r.db.QueryRow(ctx, "UPDATE users SET display_name = $2, updated_at = now() WHERE id = $1 "+
		"RETURNING id, username, display_name, status, created_at, "+
		"EXISTS (SELECT 1 FROM platform_admins pa WHERE pa.user_id = users.id)", userID, displayName).
		Scan(&u.ID, &u.Username, &u.DisplayName, &status, &u.CreatedAt, &u.PlatformAdmin)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	u.Status = model.UserStatus(status)
	return &u, nil
}

// SetUserStatus implements gateway.UserRepository (db-design.md Q15).
func (r *UserRepository) SetUserStatus(ctx context.Context, userID string, status model.UserStatus) (*model.User, error) {
	var u model.User
	var stored string
	err := r.db.QueryRow(ctx, "UPDATE users SET status = $2, updated_at = now() WHERE id = $1 "+
		"RETURNING id, username, display_name, status, created_at, "+
		"EXISTS (SELECT 1 FROM platform_admins pa WHERE pa.user_id = users.id)", userID, string(status)).
		Scan(&u.ID, &u.Username, &u.DisplayName, &stored, &u.CreatedAt, &u.PlatformAdmin)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	u.Status = model.UserStatus(stored)
	return &u, nil
}
