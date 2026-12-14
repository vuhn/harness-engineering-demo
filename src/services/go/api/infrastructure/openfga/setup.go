package openfga

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/openfga/go-sdk/client"
	"github.com/openfga/language/pkg/go/transformer"
)

// EnsureStore returns the ID of the store called name, creating it if there is
// none. More than one store of that name is an error: picking one could leave
// the service reading another one's tuples.
func EnsureStore(ctx context.Context, cfg Config, name string) (string, error) {
	cfg.StoreID, cfg.ModelID = "", ""
	c, err := NewClient(cfg)
	if err != nil {
		return "", err
	}
	list, err := c.ListStores(ctx).Options(client.ClientListStoresOptions{Name: &name}).Execute()
	if err != nil {
		return "", fmt.Errorf("list stores: %w", err)
	}
	switch stores := list.GetStores(); len(stores) {
	case 0:
		created, err := c.CreateStore(ctx).Body(client.ClientCreateStoreRequest{Name: name}).Execute()
		if err != nil {
			return "", fmt.Errorf("create store: %w", err)
		}
		return created.GetId(), nil
	case 1:
		return stores[0].GetId(), nil
	default:
		return "", fmt.Errorf("%d stores are called %q: delete all but one", len(stores), name)
	}
}

// WriteModel writes the model, given in the OpenFGA DSL, to the store of cfg and
// returns its ID. Every call adds a model version.
func WriteModel(ctx context.Context, cfg Config, dsl string) (string, error) {
	cfg.ModelID = ""
	c, err := NewClient(cfg)
	if err != nil {
		return "", err
	}
	body, err := transformer.TransformDSLToJSON(dsl)
	if err != nil {
		return "", fmt.Errorf("parse model: %w", err)
	}
	var request client.ClientWriteAuthorizationModelRequest
	if err := json.Unmarshal([]byte(body), &request); err != nil {
		return "", fmt.Errorf("parse model: %w", err)
	}
	written, err := c.WriteAuthorizationModel(ctx).Body(request).Execute()
	if err != nil {
		return "", fmt.Errorf("write model: %w", err)
	}
	return written.GetAuthorizationModelId(), nil
}
