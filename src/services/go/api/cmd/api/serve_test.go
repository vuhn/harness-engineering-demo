package main

import (
	"context"
	"errors"
	"net"
	"testing"
	"testing/synctest"
	"time"

	"go.uber.org/goleak"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

// slowHealth answers a health check after takes, or gives up with the call.
type slowHealth struct {
	healthpb.UnimplementedHealthServer
	takes time.Duration
}

func (s slowHealth) Check(ctx context.Context, _ *healthpb.HealthCheckRequest) (*healthpb.HealthCheckResponse, error) {
	select {
	case <-time.After(s.takes):
		return &healthpb.HealthCheckResponse{}, nil
	case <-ctx.Done():
		return nil, status.FromContextError(ctx.Err()).Err()
	}
}

// Time is the fake clock of synctest, so the durations are exact and cost nothing.
func TestServeStopsWithACallInFlight(t *testing.T) {
	type stopCase struct {
		takes    time.Duration
		wantCode codes.Code
		wantWait time.Duration // from the stop until serve returns
	}
	const grace = 10 * time.Second
	tests := map[string]stopCase{
		"the call is finished first":    {takes: 5 * time.Second, wantCode: codes.OK, wantWait: 5 * time.Second},
		"a stuck call is cut off after": {takes: time.Hour, wantCode: codes.Unavailable, wantWait: grace},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			defer goleak.VerifyNone(t, goleak.IgnoreCurrent())
			synctest.Test(t, func(t *testing.T) {
				lis := bufconn.Listen(1 << 20)
				srv := grpc.NewServer()
				healthpb.RegisterHealthServer(srv, slowHealth{takes: tc.takes})
				conn, err := grpc.NewClient("passthrough:///api", grpc.WithTransportCredentials(insecure.NewCredentials()),
					grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }))
				if err != nil {
					t.Fatal(err)
				}
				defer func() { _ = conn.Close() }()

				ctx, stop := context.WithCancel(t.Context())
				served, answered := make(chan error, 1), make(chan error, 1)
				go func() { served <- serve(ctx, srv, lis, grace) }()
				go func() {
					_, err := healthpb.NewHealthClient(conn).Check(t.Context(), &healthpb.HealthCheckRequest{})
					answered <- err
				}()
				synctest.Wait() // the call is in the handler

				start := time.Now()
				stop()
				serveErr := <-served
				wait := time.Since(start)

				if code := status.Code(<-answered); serveErr != nil || code != tc.wantCode || wait != tc.wantWait {
					t.Errorf("serve = %v after %v, call = %v; want nil after %v, %v",
						serveErr, wait, code, tc.wantWait, tc.wantCode)
				}
			})
		})
	}
}

func TestServeReturnsAListenerFailure(t *testing.T) {
	defer goleak.VerifyNone(t, goleak.IgnoreCurrent())
	lis := bufconn.Listen(1)
	if err := lis.Close(); err != nil {
		t.Fatal(err)
	}

	srv := grpc.NewServer()

	if err := serve(t.Context(), srv, lis, time.Second); err == nil {
		t.Error("serve returned no error for a closed listener")
	}
	if err := srv.Serve(lis); !errors.Is(err, grpc.ErrServerStopped) {
		t.Errorf("the server was left running: %v", err)
	}
}
