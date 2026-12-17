package gateway

import "context"

// PlatformAdminStore is the platform admins as one unit of work reads and changes
// them. A failure is returned as the store gave it.
type PlatformAdminStore interface {
	// Add makes the user a platform admin. A user who is one already is not an
	// error.
	Add(ctx context.Context, userID string) error
	// Remove takes the role from the user.
	Remove(ctx context.Context, userID string) error
	// CountActive counts the platform admins who are active users.
	CountActive(ctx context.Context) (int, error)
}
