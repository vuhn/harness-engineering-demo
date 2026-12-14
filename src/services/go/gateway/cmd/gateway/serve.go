package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"
)

// how long the requests in flight have to finish once the server is told to stop
const shutdownGrace = 10 * time.Second

// serve serves until ctx is done or the listener fails. Once ctx is done it takes
// no new request, waits up to grace for those in flight and then closes their
// connections. Closing does not wait for the handlers: after a cut-off some may
// still be running when serve returns, and their calls to api then fail.
func serve(ctx context.Context, srv *http.Server, lis net.Listener, grace time.Duration) error {
	failed := make(chan error, 1) // buffered: the goroutine never blocks
	go func() { failed <- srv.Serve(lis) }()

	select {
	case err := <-failed:
		_ = srv.Close()
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	// ctx is done already: the wait has its own deadline
	deadline, cancel := context.WithTimeout(context.WithoutCancel(ctx), grace)
	defer cancel()
	if err := srv.Shutdown(deadline); err != nil {
		_ = srv.Close()
	}
	<-failed // Serve has returned: its error only says that the server was closed
	return nil
}
