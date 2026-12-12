// Command api starts the gRPC api service.
package main

import (
	"log"
	"net"
	"os"
)

const mockActor = "mock-user"

func main() {
	cfg := config{addr: "127.0.0.1:50051", actor: mockActor, allowedActors: []string{mockActor}}
	if v := os.Getenv("API_ADDR"); v != "" {
		cfg.addr = v
	}
	lis, err := net.Listen("tcp", cfg.addr)
	if err != nil {
		log.Fatalf("listen: %v", err)
	}
	log.Printf("api listening on %s", lis.Addr())
	if err := build(cfg).Serve(lis); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
