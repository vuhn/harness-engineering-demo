package usecase

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
)

// PasswordSignIn gives a token for a right username and password. It is public:
// it runs before the caller is known (docs/permissions-list.md "Public sign-in").
type PasswordSignIn interface {
	SignIn(ctx context.Context, in input.PasswordSignIn) (*output.PasswordSignIn, error)
}
