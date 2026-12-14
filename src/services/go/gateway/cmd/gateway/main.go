// Command gateway starts the REST gateway in front of the api service.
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

// run serves until SIGINT, SIGTERM or a failure, and closes the connection to
// api after the server has stopped.
func run() error {
	cfg := loadConfig(os.Getenv)
	srv, closeAPI, err := build(context.Background(), cfg)
	if err != nil {
		return fmt.Errorf("build: %w", err)
	}
	defer func() { _ = closeAPI() }()

	lis, err := net.Listen("tcp", cfg.addr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	context.AfterFunc(ctx, stop) // a second signal ends the process at once
	log.Printf("gateway listening on %s, api at %s", lis.Addr(), cfg.apiTarget)
	return serve(ctx, srv, lis, shutdownGrace)
}
