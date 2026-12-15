package gateway

import "context"

// PasswordHasher turns a password into what is stored of it.
type PasswordHasher interface {
	// Hash returns the hash that PasswordVerifier checks the password against.
	// It waits for its turn until ctx ends.
	Hash(ctx context.Context, password string) (string, error)
}
