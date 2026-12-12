// Package helper holds shared rule interfaces (not operations).
package helper

import "context"

// Authorizer decides whether an actor may do an action. It returns nil only
// when the actor is allowed; any other result means denied (fail closed).
type Authorizer interface {
	Authorize(ctx context.Context, actor string, action string) error
}
