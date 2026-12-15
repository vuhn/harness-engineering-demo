// Package openfgatest gives live tests a throwaway OpenFGA store, so that the
// developer's own store is never touched. It is imported only by tests.
package openfgatest

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/openfga"
)

// Server returns the OpenFGA server of the live tests, without a store. It skips
// the test when none is configured.
func Server(t *testing.T) openfga.Config {
	t.Helper()
	cfg := openfga.Config{APIURL: os.Getenv("TEST_FGA_API_URL"), APIToken: os.Getenv("TEST_FGA_API_TOKEN")}
	if cfg.APIURL == "" {
		t.Skip("TEST_FGA_API_URL is not set: run make live-test")
	}
	return cfg
}

// NewStore creates a store holding the model and deletes it after the test.
func NewStore(t *testing.T, model string) openfga.Config {
	t.Helper()
	ctx := context.Background()
	cfg := Server(t)
	id, err := openfga.EnsureStore(ctx, cfg, fmt.Sprintf("kh-test-%d", time.Now().UnixNano()))
	if err != nil {
		t.Fatal(err)
	}
	cfg.StoreID = id
	DeleteStoreAfter(t, cfg)
	if cfg.ModelID, err = openfga.WriteModel(ctx, cfg, model); err != nil {
		t.Fatal(err)
	}
	return cfg
}

// DeleteStoreAfter deletes the store of cfg when the test ends.
func DeleteStoreAfter(t *testing.T, cfg openfga.Config) {
	t.Helper()
	t.Cleanup(func() {
		c, err := openfga.NewClient(cfg)
		if err == nil {
			_, err = c.DeleteStore(context.Background()).Execute()
		}
		if err != nil {
			t.Error(err)
		}
	})
}
