package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	"github.com/vuhn/harness-engineering-demo/api/domain/gateway"
	grpchandler "github.com/vuhn/harness-engineering-demo/api/handler/grpc"
	grpchelper "github.com/vuhn/harness-engineering-demo/api/handler/grpc/helper"
	"github.com/vuhn/harness-engineering-demo/api/handler/interceptor"
	"github.com/vuhn/harness-engineering-demo/api/infrastructure/argon2"
	"github.com/vuhn/harness-engineering-demo/api/infrastructure/jwt"
	"github.com/vuhn/harness-engineering-demo/api/infrastructure/memory"
	"github.com/vuhn/harness-engineering-demo/api/infrastructure/mock"
	"github.com/vuhn/harness-engineering-demo/api/infrastructure/postgres"
	"github.com/vuhn/harness-engineering-demo/api/service"
	servicehelper "github.com/vuhn/harness-engineering-demo/api/service/helper"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

const (
	// the shortest token secret accepted, in bytes
	minSecretBytes = 32
	tokenIssuer    = "knowledge-hub-api"
)

// config is read from the environment by main, the only place that does.
type config struct {
	addr  string
	actor string // the mock identity attached to every SayHello call
	// allowedActors are the actors the mock authorizer allows.
	allowedActors []string
	databaseURL   string
	tokenSecret   string
}

// loadConfig applies the environment over the defaults and names the first
// setting that is missing or unusable.
func loadConfig(getenv func(string) string) (*config, error) {
	cfg := config{addr: "127.0.0.1:50051", actor: mockActor, allowedActors: []string{mockActor},
		databaseURL: getenv("DATABASE_URL"), tokenSecret: getenv("AUTH_TOKEN_SECRET")}
	if v := getenv("API_ADDR"); v != "" {
		cfg.addr = v
	}
	if cfg.databaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is not set: run make fga-setup, then make run")
	}
	if len(cfg.tokenSecret) < minSecretBytes {
		return nil, fmt.Errorf("AUTH_TOKEN_SECRET needs at least %d bytes: run make fga-setup, then make run", minSecretBytes)
	}
	return &cfg, nil
}

// build is the composition root: with newServer, the only code that names
// concrete types. The returned function closes the database pool, which connects
// on first use.
func build(ctx context.Context, cfg config) (*grpc.Server, func(), error) {
	pool, err := postgres.Open(ctx, cfg.databaseURL)
	if err != nil {
		return nil, nil, err
	}
	srv, err := newServer(cfg, postgres.NewUserRepository(pool), slog.New(slog.NewJSONHandler(os.Stderr, nil)))
	if err != nil {
		pool.Close()
		return nil, nil, err
	}
	return srv, pool.Close, nil
}

// newServer wires the server over the stored data, which tests replace.
func newServer(cfg config, users gateway.UserRepository, logger *slog.Logger) (*grpc.Server, error) {
	// every layer's records carry the request id of the call
	logger = slog.New(interceptor.NewRequestIDHandler(logger.Handler()))
	validator := grpchelper.NewStructValidator()

	authorizer := servicehelper.NewAllowListAuthorizer(cfg.allowedActors...)
	greeter := service.NewGreeterService(authorizer, mock.NewGreetingProvider())

	passwords, err := argon2.NewPasswordVerifier(service.ConcurrentVerifications)
	if err != nil {
		return nil, err
	}
	signIn := service.NewPasswordSignInService(
		memory.NewSignInLimiter(service.SignInFailureLimit, service.SignInFailureWindow, service.SignInTrackedKeys, time.Now),
		users, passwords,
		jwt.NewTokenIssuer([]byte(cfg.tokenSecret), tokenIssuer, service.TokenLifetime, time.Now),
	)

	// the order matters: the request id first, and the response log outside the
	// error interceptor, to see the status the caller gets
	srv := grpc.NewServer(grpc.ChainUnaryInterceptor(
		interceptor.RequestLogInterceptor(logger),
		interceptor.ResponseLogInterceptor(logger, time.Now),
		interceptor.ErrorInterceptor(logger),
	))
	apiv1.RegisterGreetingServiceServer(srv, grpchandler.NewGreetingHandler(greeter, validator, cfg.actor))
	apiv1.RegisterAuthServiceServer(srv, grpchandler.NewAuthHandler(signIn, validator))
	healthpb.RegisterHealthServer(srv, health.NewServer())
	return srv, nil
}
