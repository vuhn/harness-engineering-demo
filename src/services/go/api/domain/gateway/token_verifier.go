package gateway

import "context"

// TokenVerifier reads the token a caller sends.
type TokenVerifier interface {
	// VerifyToken returns the ID of the user the token was issued to. Any token
	// that is not one of ours and still valid is an error.
	VerifyToken(ctx context.Context, token string) (string, error)
}
