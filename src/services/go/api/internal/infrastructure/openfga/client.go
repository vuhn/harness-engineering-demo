// Package openfga adapts OpenFGA: the access tuples and the store setup.
package openfga

import (
	"fmt"

	"github.com/openfga/go-sdk/client"
	"github.com/openfga/go-sdk/credentials"
)

// Config locates one OpenFGA store and the model used with it.
type Config struct {
	APIURL   string
	APIToken string // the preshared key; never log it
	StoreID  string
	ModelID  string
}

// NewClient returns an SDK client for cfg. It does not connect. StoreID and
// ModelID may be empty, for the calls that run before a store exists.
func NewClient(cfg Config) (*client.OpenFgaClient, error) {
	c, err := client.NewSdkClient(&client.ClientConfiguration{
		ApiUrl:               cfg.APIURL,
		StoreId:              cfg.StoreID,
		AuthorizationModelId: cfg.ModelID,
		Credentials: &credentials.Credentials{
			Method: credentials.CredentialsMethodApiToken,
			Config: &credentials.Config{ApiToken: cfg.APIToken},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("openfga client: %w", err)
	}
	return c, nil
}
