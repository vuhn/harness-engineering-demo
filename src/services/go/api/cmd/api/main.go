// Command api starts the gRPC api service.
package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
)

const mockActor = "mock-user"

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// run serves until it fails, closing the store before the process exits.
func run() error {
	cfg, err := loadConfig(os.Getenv)
	if err != nil {
		return err
	}
	srv, closeStore, err := build(context.Background(), *cfg)
	if err != nil {
		return fmt.Errorf("build: %w", err)
	}
	defer closeStore()
	lis, err := net.Listen("tcp", cfg.addr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	log.Printf("api listening on %s", lis.Addr())
	if err := srv.Serve(lis); err != nil {
		return fmt.Errorf("serve: %w", err)
	}
	return nil
}
