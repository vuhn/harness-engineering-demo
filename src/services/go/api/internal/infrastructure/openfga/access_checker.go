package openfga

import (
	"context"
	"fmt"
	"strconv"
	"time"

	fgasdk "github.com/openfga/go-sdk"
	"github.com/openfga/go-sdk/client"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
)

const (
	checkTimeout = 2 * time.Second
	// a batch waits for its slowest check; the server gives one 3 s
	batchTimeout = 3 * time.Second
	// OpenFGA accepts this many checks in one BatchCheck by default
	maxChecksPerBatch int32 = 50
)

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

// BatchCheck implements gateway.AccessChecker, also past the server's cache.
func (c *AccessChecker) BatchCheck(ctx context.Context, userID string, checks []model.AccessCheck) ([]bool, error) {
	if len(checks) == 0 {
		return nil, nil
	}
	items := make([]client.ClientBatchCheckItem, len(checks))
	for i, check := range checks {
		user, name, err := format(model.AccessTuple{UserID: userID, Object: check.Object})
		if err != nil {
			return nil, err
		}
		items[i] = client.ClientBatchCheckItem{User: user, Relation: string(check.Permission), Object: name, CorrelationId: strconv.Itoa(i)}
	}
	ctx, cancel := context.WithTimeout(ctx, batchTimeout)
	defer cancel()
	size := maxChecksPerBatch
	res, err := c.client.BatchCheck(ctx).
		Body(client.ClientBatchCheckRequest{Checks: items}).
		Options(client.BatchCheckOptions{MaxBatchSize: &size, Consistency: fgasdk.CONSISTENCYPREFERENCE_HIGHER_CONSISTENCY.Ptr()}).
		Execute()
	if err != nil {
		return nil, err
	}
	answers := res.GetResult()
	allowed := make([]bool, len(checks))
	for i := range checks {
		answer, ok := answers[strconv.Itoa(i)]
		if !ok {
			return nil, fmt.Errorf("openfga: no answer to check %d of %d", i, len(checks))
		}
		if answer.HasError() {
			failure := answer.GetError()
			return nil, fmt.Errorf("openfga: check %d of %d: %s", i, len(checks), failure.GetMessage())
		}
		allowed[i] = answer.GetAllowed()
	}
	return allowed, nil
}
