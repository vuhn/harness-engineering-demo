package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/openfga"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/openfga/openfgatest"
)

func setupConfig(t *testing.T) config {
	t.Helper()
	server := openfgatest.Server(t)
	return config{
		databaseURL: "postgres://localhost/knowledge_hub",
		fgaURL:      server.APIURL,
		fgaToken:    server.APIToken,
		storeName:   fmt.Sprintf("kh-test-%d", time.Now().UnixNano()),
		modelFile:   "../../openfga/model.fga",
		envFile:     filepath.Join(t.TempDir(), ".env.local"),
	}
}

func TestIntegrationSetupTwice(t *testing.T) {
	cfg := setupConfig(t)
	ctx := context.Background()
	first, err := setup(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	openfgatest.DeleteStoreAfter(t, openfga.Config{APIURL: cfg.fgaURL, APIToken: cfg.fgaToken, StoreID: first.storeID})
	secret, err := tokenSecret(cfg.envFile)
	if err != nil {
		t.Fatal(err)
	}
	second, err := setup(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if second.storeID != first.storeID {
		t.Errorf("store of the second run = %s, want %s", second.storeID, first.storeID)
	}
	content, err := os.ReadFile(cfg.envFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"DATABASE_URL='" + cfg.databaseURL + "'", "FGA_API_URL='" + cfg.fgaURL + "'", "FGA_API_TOKEN='" + cfg.fgaToken + "'",
		"FGA_STORE_ID='" + first.storeID, "FGA_MODEL_ID='" + second.modelID, "AUTH_TOKEN_SECRET='" + secret + "'",
	} {
		if !strings.Contains(string(content), want) {
			t.Errorf("env file has no %s", want)
		}
	}
	info, err := os.Stat(cfg.envFile)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("env file mode = %v, want 0600", info.Mode().Perm())
	}
}

func TestIntegrationSetupWithWrongKeyWritesNothing(t *testing.T) {
	cfg := setupConfig(t)
	cfg.fgaToken = "not-the-key"
	if _, err := setup(context.Background(), cfg); err == nil {
		t.Fatal("setup succeeded with a wrong key")
	}
	if _, err := os.Stat(cfg.envFile); !os.IsNotExist(err) {
		t.Errorf("env file exists: %v", err)
	}
}
