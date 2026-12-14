package gateway

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/domain/model"
)

// UserRepository reads the stored users.
type UserRepository interface {
	// FindUser returns the user of the username, ignoring case.
	// No such user is nil with no error. A failure is returned as the store gave it.
	FindUser(ctx context.Context, username string) (*model.User, error)
}
