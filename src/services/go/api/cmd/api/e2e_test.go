package main

import (
	"context"
	"log/slog"
	"net"
	"strings"
	"testing"
	"time"

	"go.uber.org/mock/gomock"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	gatewaymocks "github.com/vuhn/harness-engineering-demo/api/domain/gateway/mocks"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

// startServer runs the real composition root on a free port and returns a client.
func startServer(t *testing.T, cfg config) apiv1.GreetingServiceClient {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	cfg.tokenSecret = testSecret
	// SayHello reads no stored data: a call to the store would fail the test
	srv, err := newServer(cfg, stores{users: gatewaymocks.NewMockUserRepository(gomock.NewController(t))}, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)
	conn, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return apiv1.NewGreetingServiceClient(conn)
}

func TestSayHelloEndToEnd(t *testing.T) {
	type e2eCase struct {
		cfg      config
		name     string
		wantMsg  string
		wantCode codes.Code
	}

	allowed := config{actor: "mock-user", allowedActors: []string{"mock-user"}}
	tests := map[string]e2eCase{
		"empty name":    {cfg: allowed, name: "", wantMsg: "hello", wantCode: codes.OK},
		"with name":     {cfg: allowed, name: "Bo", wantMsg: "hello, Bo", wantCode: codes.OK},
		"name too long": {cfg: allowed, name: strings.Repeat("x", 101), wantCode: codes.InvalidArgument},
		// An actor that is not on the allow list is denied before any work.
		"actor not allowed": {cfg: config{actor: "intruder", allowedActors: []string{"mock-user"}}, name: "", wantCode: codes.PermissionDenied},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			client := startServer(t, tc.cfg)
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			resp, err := client.SayHello(ctx, &apiv1.SayHelloRequest{Name: tc.name})

			if got := status.Code(err); got != tc.wantCode {
				t.Fatalf("code = %v, want %v (err: %v)", got, tc.wantCode, err)
			}
			if resp.GetMessage() != tc.wantMsg {
				t.Errorf("message = %q, want %q", resp.GetMessage(), tc.wantMsg)
			}
		})
	}
}
