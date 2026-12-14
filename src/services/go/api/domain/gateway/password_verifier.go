package gateway

import "context"

// PasswordVerifier checks a password against its stored hash.
type PasswordVerifier interface {
	// Verify reports whether the password matches the hash. An empty hash stands
	// for no user: the same work is done and nothing matches. When too many
	// verifications are running it is apperror.ErrTooManyAttempts and nothing is
	// checked.
	Verify(ctx context.Context, password, hash string) (bool, error)
}
