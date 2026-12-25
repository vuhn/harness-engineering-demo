package helper

import "context"

// CallerIdentifier says who calls and checks no permission. Only two things may
// use it, which architecture_test.go checks: the tenant authorizer, and listing
// the caller's own tenants (docs/permissions-list.md "Own tenants"). Every other
// operation calls an authorizer.
type CallerIdentifier interface {
	// Identify returns the ID of the active user the token is of. Otherwise it
	// returns apperror.ErrUnauthenticated, or ErrUnavailable when that could not
	// be found out.
	Identify(ctx context.Context, token string) (string, error)
}
