// Command api starts the gRPC api service.
package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// run serves until SIGINT, SIGTERM or a failure, and closes the store after the
// server has stopped.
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
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	context.AfterFunc(ctx, stop) // a second signal ends the process at once
	log.Printf("api listening on %s", lis.Addr())
	return serve(ctx, srv, lis, shutdownGrace)
}
