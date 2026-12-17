package gateway

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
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
	// FindUserProfile returns everything about the user but the password hash.
	// No such user is nil with no error.
	FindUserProfile(ctx context.Context, userID string) (*model.User, error)
	// ListUserMemberships returns the tenants of the user that are not deleted,
	// ordered by name ignoring case, then ID.
	ListUserMemberships(ctx context.Context, userID string) ([]model.UserMembership, error)
	// CreateUser adds an active user and returns it. A username already taken,
	// ignoring case, is nil with no error, and nothing is written.
	CreateUser(ctx context.Context, params model.CreateUserParams) (*model.User, error)
	// RenameUser sets the display name and returns the user. No such user is nil
	// with no error.
	RenameUser(ctx context.Context, userID, displayName string) (*model.User, error)
	// SetUserStatus sets the status and returns the user. No such user is nil
	// with no error.
	SetUserStatus(ctx context.Context, userID string, status model.UserStatus) (*model.User, error)
}
