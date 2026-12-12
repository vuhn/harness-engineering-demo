package main

import (
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	grpchandler "github.com/vuhn/harness-engineering-demo/api/handler/grpc"
	grpchelper "github.com/vuhn/harness-engineering-demo/api/handler/grpc/helper"
	"github.com/vuhn/harness-engineering-demo/api/infrastructure/mock"
	"github.com/vuhn/harness-engineering-demo/api/service"
	servicehelper "github.com/vuhn/harness-engineering-demo/api/service/helper"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

// config is read from the environment by main, the only place that does.
type config struct {
	addr  string
	actor string // the mock identity attached to every call
	// allowedActors are the actors the mock authorizer allows.
	allowedActors []string
}

// build is the composition root: the only code that names concrete types.
func build(cfg config) *grpc.Server {
	authorizer := servicehelper.NewAllowListAuthorizer(cfg.allowedActors...)
	greetings := mock.NewGreetingProvider()
	greeter := service.NewGreeterService(authorizer, greetings)
	validator := grpchelper.NewStructValidator()
	handler := grpchandler.NewGreetingHandler(greeter, validator, cfg.actor)

	srv := grpc.NewServer()
	apiv1.RegisterGreetingServiceServer(srv, handler)
	healthpb.RegisterHealthServer(srv, health.NewServer())
	return srv
}
