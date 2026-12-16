package postgres

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
)

// PlatformAdminRepository implements gateway.PlatformAdminStore.
type PlatformAdminRepository struct {
	db querier
}

var _ gateway.PlatformAdminStore = (*PlatformAdminRepository)(nil)

// Add implements gateway.PlatformAdminStore.
func (r *PlatformAdminRepository) Add(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, "INSERT INTO platform_admins (user_id) VALUES ($1) ON CONFLICT (user_id) DO NOTHING", userID)
	return err
}

// Remove implements gateway.PlatformAdminStore.
func (r *PlatformAdminRepository) Remove(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, "DELETE FROM platform_admins WHERE user_id = $1", userID)
	return err
}

// CountActive implements gateway.PlatformAdminStore (db-design.md Q12).
func (r *PlatformAdminRepository) CountActive(ctx context.Context) (int, error) {
	var n int
	err := r.db.QueryRow(ctx, "SELECT count(*) FROM platform_admins pa JOIN users u ON u.id = pa.user_id "+
		"WHERE u.status = 'active'").Scan(&n)
	return n, err
}
