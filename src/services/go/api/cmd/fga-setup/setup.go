package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/openfga"
)

const (
	storeName  = "knowledge-hub"
	secretName = "AUTH_TOKEN_SECRET"
	// the shortest token secret api accepts, in bytes
	minSecretBytes = 32
)

type config struct {
	databaseURL string
	fgaURL      string
	fgaToken    string
	storeName   string
	modelFile   string
	envFile     string
}

type result struct {
	storeID string
	modelID string
}

// loadConfig reads every setting from the environment and names the first one
// that is missing. The store name and the file paths come from flags.
func loadConfig(getenv func(string) string) (*config, error) {
	cfg := config{storeName: storeName}
	for _, setting := range []struct {
		name  string
		value *string
	}{
		{"DATABASE_URL", &cfg.databaseURL},
		{"FGA_API_URL", &cfg.fgaURL},
		{"FGA_API_TOKEN", &cfg.fgaToken},
	} {
		if *setting.value = getenv(setting.name); *setting.value == "" {
			return nil, errors.New(setting.name + " is not set: run make fga-setup")
		}
	}
	return &cfg, nil
}

// setup writes the env file only after the store and the model are in place.
func setup(ctx context.Context, cfg config) (*result, error) {
	model, err := os.ReadFile(cfg.modelFile)
	if err != nil {
		return nil, fmt.Errorf("read model: %w", err)
	}
	fga := openfga.Config{APIURL: cfg.fgaURL, APIToken: cfg.fgaToken}
	if fga.StoreID, err = openfga.EnsureStore(ctx, fga, cfg.storeName); err != nil {
		return nil, err
	}
	if fga.ModelID, err = openfga.WriteModel(ctx, fga, string(model)); err != nil {
		return nil, err
	}
	secret, err := tokenSecret(cfg.envFile)
	if err != nil {
		return nil, err
	}
	if err := writeEnvFile(cfg.envFile, [][2]string{
		{"DATABASE_URL", cfg.databaseURL},
		{"FGA_API_URL", cfg.fgaURL},
		{"FGA_API_TOKEN", cfg.fgaToken},
		{"FGA_STORE_ID", fga.StoreID},
		{"FGA_MODEL_ID", fga.ModelID},
		{secretName, secret},
	}); err != nil {
		return nil, err
	}
	return &result{storeID: fga.StoreID, modelID: fga.ModelID}, nil
}

// tokenSecret keeps the secret already in the env file, so that tokens stay
// valid across runs, and otherwise makes a random one.
func tokenSecret(envFile string) (string, error) {
	content, err := os.ReadFile(envFile)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("read env file: %w", err)
	}
	for line := range strings.Lines(string(content)) {
		if value, found := strings.CutPrefix(strings.TrimSpace(line), secretName+"="); found {
			if value = strings.Trim(value, "'"); len(value) >= minSecretBytes {
				return value, nil
			}
		}
	}
	random := make([]byte, minSecretBytes)
	if _, err := rand.Read(random); err != nil {
		return "", fmt.Errorf("make token secret: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(random), nil
}

// writeEnvFile replaces the file in one step, readable by its owner only. The
// shell loads it, so every value is single-quoted.
func writeEnvFile(path string, values [][2]string) (err error) {
	var content strings.Builder
	content.WriteString("# Written by make fga-setup. Local development values: do not commit.\n")
	for _, v := range values {
		if strings.ContainsAny(v[1], "'\n") {
			return fmt.Errorf("%s holds a quote or a line break", v[0])
		}
		fmt.Fprintf(&content, "%s='%s'\n", v[0], v[1])
	}
	// CreateTemp makes the file with mode 0600
	temp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+"-*")
	if err != nil {
		return fmt.Errorf("write env file: %w", err)
	}
	defer func() {
		if err != nil {
			_ = os.Remove(temp.Name())
		}
	}()
	_, err = temp.WriteString(content.String())
	if err = errors.Join(err, temp.Close()); err != nil {
		return fmt.Errorf("write env file: %w", err)
	}
	if err = os.Rename(temp.Name(), path); err != nil {
		return fmt.Errorf("write env file: %w", err)
	}
	return nil
}
