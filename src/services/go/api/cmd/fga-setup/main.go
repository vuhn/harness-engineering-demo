// Command fga-setup creates the local OpenFGA store, writes the access model and
// writes the env file the api commands are started with. It is an operator
// command, outside the permission model (docs/permissions-list.md).
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"time"
)

const storeName = "knowledge-hub"

func main() {
	cfg := config{storeName: storeName}
	flag.StringVar(&cfg.modelFile, "model", "openfga/model.fga", "the access model")
	flag.StringVar(&cfg.envFile, "env-file", ".env.local", "the env file to write")
	flag.Parse()
	for name, value := range map[string]*string{
		"DATABASE_URL":  &cfg.databaseURL,
		"FGA_API_URL":   &cfg.fgaURL,
		"FGA_API_TOKEN": &cfg.fgaToken,
	} {
		if *value = os.Getenv(name); *value == "" {
			log.Fatal(errors.New(name + " is not set: run make fga-setup"))
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	out, err := run(ctx, cfg)
	if err != nil {
		cancel()
		log.Fatal(err)
	}
	fmt.Printf("store %s, model %s; wrote %s\n", out.storeID, out.modelID, cfg.envFile)
}
