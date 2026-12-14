// Package helper holds shared rule interfaces (not operations).
package helper

import "context"

// ActorAuthorizer decides whether an actor may do an action, for the demo
// SayHello only. It returns nil only when the actor is allowed; any other result
// means denied (fail closed).
type ActorAuthorizer interface {
	Authorize(ctx context.Context, actor string, action string) error
}
