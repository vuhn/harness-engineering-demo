// Command fga-setup creates the local OpenFGA store, writes the access model and
// writes the env file the api commands are started with. It is an operator
// command, outside the permission model (docs/permissions-list.md).
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := loadConfig(os.Getenv)
	if err != nil {
		return err
	}
	flag.StringVar(&cfg.modelFile, "model", "openfga/model.fga", "the access model")
	flag.StringVar(&cfg.envFile, "env-file", ".env.local", "the env file to write")
	flag.Parse()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	out, err := setup(ctx, *cfg)
	if err != nil {
		return err
	}
	fmt.Printf("store %s, model %s; wrote %s\n", out.storeID, out.modelID, cfg.envFile)
	return nil
}
