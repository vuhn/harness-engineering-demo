package openfga

import (
	"context"
	"time"

	fgasdk "github.com/openfga/go-sdk"
	"github.com/openfga/go-sdk/client"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
)

const checkTimeout = 2 * time.Second

// AccessChecker implements gateway.AccessChecker.
type AccessChecker struct {
	client *client.OpenFgaClient
}

var _ gateway.AccessChecker = (*AccessChecker)(nil)

// NewAccessChecker returns a checker on the store and model of the client.
func NewAccessChecker(c *client.OpenFgaClient) *AccessChecker {
	return &AccessChecker{client: c}
}

// Check implements gateway.AccessChecker. It reads past the server's cache, so a
// removed tuple denies the next request.
func (c *AccessChecker) Check(ctx context.Context, userID string, permission model.Permission, object model.Object) (bool, error) {
	user, name, err := format(model.AccessTuple{UserID: userID, Object: object})
	if err != nil {
		return false, err
	}
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	res, err := c.client.Check(ctx).
		Body(client.ClientCheckRequest{User: user, Relation: string(permission), Object: name}).
		Options(client.ClientCheckOptions{Consistency: fgasdk.CONSISTENCYPREFERENCE_HIGHER_CONSISTENCY.Ptr()}).
		Execute()
	if err != nil {
		return false, err
	}
	return res.GetAllowed(), nil
}
