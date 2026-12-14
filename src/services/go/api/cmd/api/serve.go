package main

import (
	"context"
	"fmt"
	"net"
	"time"

	"google.golang.org/grpc"
)

// how long the calls in flight have to finish once the server is told to stop
const shutdownGrace = 10 * time.Second

// serve serves until ctx is done or the listener fails. Once ctx is done it takes
// no new call, waits up to grace for those in flight and then cuts them off. It
// returns with the server stopped, so what the handlers use can be closed.
//
// Cutting a call off cancels its context, and serve still waits for its handler
// to return: a handler that ignores its context can hold serve past grace.
func serve(ctx context.Context, srv *grpc.Server, lis net.Listener, grace time.Duration) error {
	failed := make(chan error, 1) // buffered: the goroutine never blocks
	go func() { failed <- srv.Serve(lis) }()

	select {
	case err := <-failed:
		srv.Stop()
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	force := time.AfterFunc(grace, srv.Stop)
	defer force.Stop()
	srv.GracefulStop()
	<-failed // Serve has returned: its error only says that the server was stopped
	return nil
}
