package main

import (
	"context"
	"errors"

	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/openfga"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/postgres"
	"github.com/vuhn/harness-engineering-demo/api/internal/service"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
)

// records read at a time (db-design.md Q13)
const pageSize = 1000

type config struct {
	databaseURL string
	fga         openfga.Config
	pageSize    int
}

// loadConfig reads every setting and names the first one that is missing.
func loadConfig(getenv func(string) string) (*config, error) {
	cfg := config{pageSize: pageSize}
	for _, setting := range []struct {
		name  string
		value *string
	}{
		{"DATABASE_URL", &cfg.databaseURL},
		{"FGA_API_URL", &cfg.fga.APIURL},
		{"FGA_API_TOKEN", &cfg.fga.APIToken},
		{"FGA_STORE_ID", &cfg.fga.StoreID},
		{"FGA_MODEL_ID", &cfg.fga.ModelID},
	} {
		if *setting.value = getenv(setting.name); *setting.value == "" {
			return nil, errors.New(setting.name + " is not set: run make fga-setup, then make fga-load")
		}
	}
	return &cfg, nil
}

// load is the composition root: it builds the loader and runs it once.
func load(ctx context.Context, cfg config) (*output.AccessLoader, error) {
	pool, err := postgres.Open(ctx, cfg.databaseURL)
	if err != nil {
		return nil, err
	}
	defer pool.Close()
	client, err := openfga.NewClient(cfg.fga)
	if err != nil {
		return nil, err
	}
	loader := service.NewAccessLoaderService(postgres.NewUnitOfWork(pool), openfga.NewAccessWriter(client), cfg.pageSize)
	return loader.LoadAccess(ctx, input.AccessLoader{})
}
