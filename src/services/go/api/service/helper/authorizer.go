// Package helper holds business rules shared by several services.
package helper

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
)

// AllowListAuthorizer allows only the listed actors, for every action.
// It stands in for a real permission model, which does not exist yet.
type AllowListAuthorizer struct {
	allowed map[string]struct{}
}

// NewAllowListAuthorizer builds an authorizer that allows the given actors.
func NewAllowListAuthorizer(actors ...string) *AllowListAuthorizer {
	allowed := make(map[string]struct{}, len(actors))
	for _, a := range actors {
		allowed[a] = struct{}{}
	}
	return &AllowListAuthorizer{allowed: allowed}
}

// Authorize implements usecase/helper.Authorizer.
func (a *AllowListAuthorizer) Authorize(_ context.Context, actor string, _ string) error {
	if _, ok := a.allowed[actor]; !ok || actor == "" { // an empty actor is never allowed (fail closed)
		return apperror.ErrPermissionDenied
	}
	return nil
}
