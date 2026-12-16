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
