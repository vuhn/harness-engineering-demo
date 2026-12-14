package main

import (
	"context"
	"errors"
	"net"
	"net/http"
	"testing"
	"testing/synctest"
	"time"

	"go.uber.org/goleak"
	"google.golang.org/grpc/test/bufconn"
)

// Time is the fake clock of synctest, so waiting costs nothing. Shutdown looks
// for finished requests on a timer of up to half a second, so the wait is
// checked within a second.
func TestServeStopsWithARequestInFlight(t *testing.T) {
	type stopCase struct {
		takes      time.Duration
		wantStatus int // 0 when the request gets no answer
		wantWait   time.Duration
	}
	const grace = 10 * time.Second
	tests := map[string]stopCase{
		"the request is finished first":    {takes: 5 * time.Second, wantStatus: http.StatusOK, wantWait: 5 * time.Second},
		"a stuck request is cut off after": {takes: time.Hour, wantWait: grace},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			defer goleak.VerifyNone(t, goleak.IgnoreCurrent())
			synctest.Test(t, func(t *testing.T) {
				lis := bufconn.Listen(1 << 20)
				srv := &http.Server{Handler: http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
					select {
					case <-time.After(tc.takes):
					case <-r.Context().Done():
					}
				})}
				transport := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
					return lis.DialContext(ctx)
				}}
				defer transport.CloseIdleConnections()

				ctx, stop := context.WithCancel(t.Context())
				served, answered := make(chan error, 1), make(chan int, 1)
				go func() { served <- serve(ctx, srv, lis, grace) }()
				go func() {
					status := 0
					if resp, err := (&http.Client{Transport: transport}).Get("http://gateway"); err == nil {
						status = resp.StatusCode
						_ = resp.Body.Close()
					}
					answered <- status
				}()
				synctest.Wait() // the request is in the handler

				start := time.Now()
				stop()
				serveErr := <-served
				wait := time.Since(start)

				status := <-answered
				if serveErr != nil || status != tc.wantStatus || wait < tc.wantWait || wait >= tc.wantWait+time.Second {
					t.Errorf("serve = %v after %v, status = %d; want nil after %v, %d",
						serveErr, wait, status, tc.wantWait, tc.wantStatus)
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

	srv := &http.Server{}

	if err := serve(t.Context(), srv, lis, time.Second); err == nil {
		t.Error("serve returned no error for a closed listener")
	}
	if err := srv.Serve(lis); !errors.Is(err, http.ErrServerClosed) {
		t.Errorf("the server was left running: %v", err)
	}
}
