package main

import (
	"context"
	"net/http"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	httphandler "github.com/vuhn/harness-engineering-demo/gateway/internal/handler/http"
	"github.com/vuhn/harness-engineering-demo/gateway/internal/handler/http/admin"
)

// config is the gateway's configuration.
type config struct {
	addr      string
	apiTarget string        // gRPC address of the api service
	timeout   time.Duration // deadline of a call to the api service
}

// loadConfig applies the environment over the defaults. The default address is
// loopback on purpose: the gateway must be exposed deliberately.
func loadConfig(getenv func(string) string) config {
	cfg := config{addr: "127.0.0.1:8080", apiTarget: "127.0.0.1:50051", timeout: 5 * time.Second}
	if v := getenv("GATEWAY_ADDR"); v != "" {
		cfg.addr = v
	}
	if v := getenv("API_TARGET"); v != "" {
		cfg.apiTarget = v
	}
	return cfg
}

// build is the composition root. The returned function closes the connection
// to the api service, which is dialed on first use.
func build(ctx context.Context, cfg config) (*http.Server, func() error, error) {
	api, err := grpc.NewClient(cfg.apiTarget, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, nil, err
	}
	handler, err := httphandler.New(ctx, api, cfg.timeout, admin.Register)
	if err != nil {
		_ = api.Close()
		return nil, nil, err
	}
	// ReadTimeout also bounds a slow body, which anyone may send to sign-in.
	srv := &http.Server{Addr: cfg.addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second}
	return srv, api.Close, nil
}
