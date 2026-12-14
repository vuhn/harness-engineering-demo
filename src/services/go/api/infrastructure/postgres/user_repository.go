package postgres

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vuhn/harness-engineering-demo/api/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/domain/model"
)

// UserRepository implements gateway.UserRepository.
type UserRepository struct {
	pool *pgxpool.Pool
}

var _ gateway.UserRepository = (*UserRepository)(nil)

// NewUserRepository returns a repository on the pool.
func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

// FindUser implements gateway.UserRepository (db-design.md Q1).
func (r *UserRepository) FindUser(ctx context.Context, username string) (*model.User, error) {
	// Postgres text holds no NUL byte, so no stored username has one.
	if strings.ContainsRune(username, 0) {
		return nil, nil
	}
	var u model.User
	var status string
	err := r.pool.QueryRow(ctx, "SELECT id, password_hash, status FROM users WHERE lower(username) = lower($1)", username).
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
	err := r.pool.QueryRow(ctx, "SELECT id, status FROM users WHERE id = $1", userID).Scan(&u.ID, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	u.Status = model.UserStatus(status)
	return &u, nil
}
