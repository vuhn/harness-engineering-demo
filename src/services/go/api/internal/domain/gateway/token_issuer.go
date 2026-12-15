package gateway

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
)

// TokenIssuer makes the token a signed-in user sends with later requests.
type TokenIssuer interface {
	IssueToken(ctx context.Context, userID string) (*model.AccessToken, error)
}
