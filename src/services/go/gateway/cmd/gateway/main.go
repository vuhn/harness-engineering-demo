// Command gateway starts the REST gateway in front of the api service.
package main

import (
	"context"
	"log"
	"net"
	"os"
)

func main() {
	cfg := loadConfig(os.Getenv)
	srv, closeAPI, err := build(context.Background(), cfg)
	if err != nil {
		log.Fatalf("build: %v", err)
	}
	defer func() { _ = closeAPI() }()

	lis, err := net.Listen("tcp", cfg.addr)
	if err != nil {
		log.Fatalf("listen: %v", err)
	}
	log.Printf("gateway listening on %s, api at %s", lis.Addr(), cfg.apiTarget)
	if err := srv.Serve(lis); err != nil {
		log.Printf("serve: %v", err)
	}
}
