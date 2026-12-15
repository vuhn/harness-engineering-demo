package gateway

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/domain/model"
)

// UserRepository reads and writes the stored users.
type UserRepository interface {
	// FindUser returns the user of the username, ignoring case.
	// No such user is nil with no error. A failure is returned as the store gave it.
	FindUser(ctx context.Context, username string) (*model.User, error)
	// FindUserByID returns the ID and status of the user, without the password
	// hash. No such user is nil with no error. A failure is returned as the
	// store gave it.
	FindUserByID(ctx context.Context, userID string) (*model.User, error)
	// ListUsers returns the users after the cursor, ordered by username
	// ignoring case, without password hashes. A failure is returned as the
	// store gave it.
	ListUsers(ctx context.Context, params model.ListUsersParams) ([]model.User, error)
}
