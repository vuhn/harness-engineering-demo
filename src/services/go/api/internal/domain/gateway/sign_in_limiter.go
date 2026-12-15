package gateway

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
)

// SignInLimiter bounds how often sign-in may fail for one key.
type SignInLimiter interface {
	// Reserve admits one attempt, counting it against the key until it is
	// finished, so that attempts made at once cannot pass the limit together. A
	// key with no attempt left is apperror.ErrTooManyAttempts.
	Reserve(ctx context.Context, key model.SignInKey) error
	// Finish ends an admitted attempt. Call it exactly once per successful Reserve.
	Finish(ctx context.Context, key model.SignInKey, outcome model.SignInOutcome)
}
