package main

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

// stubAPI stands in for the api service (the gateway never imports it). It
// records what reached it.
type stubAPI struct {
	apiv1.UnimplementedGreetingServiceServer
	err   error
	block bool
	leak  bool // send response header and trailer metadata

	// The handler may still run after the client got its answer (a timeout), so
	// what it records is guarded.
	mu    sync.Mutex
	calls int
	name  string
	md    metadata.MD
}

// seen returns what reached the stub.
func (s *stubAPI) seen() (calls int, name string, md metadata.MD) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls, s.name, s.md
}

func (s *stubAPI) SayHello(ctx context.Context, req *apiv1.SayHelloRequest) (*apiv1.SayHelloResponse, error) {
	s.mu.Lock()
	s.calls++
	s.name = req.GetName()
	s.md, _ = metadata.FromIncomingContext(ctx)
	s.mu.Unlock()
	if s.leak {
		if err := grpc.SetHeader(ctx, metadata.Pairs("x-internal", "10.0.0.9:5432")); err != nil {
			return nil, err
		}
		if err := grpc.SetTrailer(ctx, metadata.Pairs("x-debug", "trace")); err != nil {
			return nil, err
		}
	}
	if s.block {
		<-ctx.Done()
		return nil, status.FromContextError(ctx.Err()).Err()
	}
	if s.err != nil {
		return nil, s.err
	}
	return &apiv1.SayHelloResponse{Message: "hello, " + req.GetName()}, nil
}

// startAPI serves stub on a free port and returns its address.
func startAPI(t *testing.T, stub *stubAPI) string {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := grpc.NewServer()
	apiv1.RegisterGreetingServiceServer(srv, stub)
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)
	return lis.Addr().String()
}

// startGateway runs the real composition root on a free port and returns its URL.
func startGateway(t *testing.T, cfg config) string {
	t.Helper()
	srv, closeAPI, err := build(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(func() {
		_ = srv.Close()
		_ = closeAPI()
	})
	return "http://" + lis.Addr().String()
}

func do(t *testing.T, method, url string, header map[string]string, body string) (int, string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	var out struct {
		Message string `json:"message"`
	}
	if len(raw) > 0 && json.Unmarshal(raw, &out) != nil {
		out.Message = string(raw)
	}
	return resp.StatusCode, out.Message
}

func TestGreetingEndToEnd(t *testing.T) {
	type e2eCase struct {
		stub       *stubAPI
		method     string
		path       string
		wantStatus int
		wantMsg    string
		wantName   string // name that reached the api
		wantCalls  int
	}

	tests := map[string]e2eCase{
		"ok": {stub: &stubAPI{}, method: http.MethodGet, path: "/v1/greeting?name=Bo", wantCalls: 1, wantStatus: http.StatusOK, wantMsg: "hello, Bo", wantName: "Bo"},
		"denied": {stub: &stubAPI{err: status.Error(codes.PermissionDenied, "permission denied")}, method: http.MethodGet,
			path: "/v1/greeting", wantCalls: 1, wantStatus: http.StatusForbidden, wantMsg: "permission denied"},
		"invalid": {stub: &stubAPI{err: status.Error(codes.InvalidArgument, "invalid input")}, method: http.MethodGet,
			path: "/v1/greeting?name=x", wantCalls: 1, wantStatus: http.StatusBadRequest, wantMsg: "invalid input", wantName: "x"},
		"slow api": {stub: &stubAPI{block: true}, method: http.MethodGet, path: "/v1/greeting",
			wantCalls: 1, wantStatus: http.StatusGatewayTimeout, wantMsg: "Gateway Timeout"},
		"form post does not reach a get route": {stub: &stubAPI{}, method: http.MethodPost, path: "/v1/greeting",
			wantCalls: 0, wantStatus: http.StatusNotImplemented, wantMsg: "Not Implemented"},
		"unknown route": {stub: &stubAPI{}, method: http.MethodGet, path: "/v1/nope", wantCalls: 0, wantStatus: http.StatusNotFound, wantMsg: "Not Found"},
		"health":        {stub: &stubAPI{}, method: http.MethodGet, path: "/healthz", wantCalls: 0, wantStatus: http.StatusOK},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			url := startGateway(t, config{apiTarget: startAPI(t, tc.stub), timeout: 500 * time.Millisecond})

			code, msg := do(t, tc.method, url+tc.path, map[string]string{"Content-Type": "application/x-www-form-urlencoded"}, "")

			if code != tc.wantStatus {
				t.Errorf("status = %d, want %d", code, tc.wantStatus)
			}
			if msg != tc.wantMsg {
				t.Errorf("message = %q, want %q", msg, tc.wantMsg)
			}
			calls, reached, _ := tc.stub.seen()
			if calls != tc.wantCalls {
				t.Errorf("calls to api = %d, want %d", calls, tc.wantCalls)
			}
			if reached != tc.wantName {
				t.Errorf("name at api = %q, want %q", reached, tc.wantName)
			}
		})
	}
}

func TestOnlyAuthorizationIsForwarded(t *testing.T) {
	stub := &stubAPI{}
	url := startGateway(t, config{apiTarget: startAPI(t, stub), timeout: 5 * time.Second})

	code, _ := do(t, http.MethodGet, url+"/v1/greeting", map[string]string{
		"Authorization":         "Bearer token-1",
		"Grpc-Metadata-X-Actor": "intruder",
		"Cookie":                "session=1",
	}, "")

	if code != http.StatusOK {
		t.Fatalf("status = %d, want 200", code)
	}
	_, _, md := stub.seen()
	if got := md.Get("authorization"); len(got) != 1 || got[0] != "Bearer token-1" {
		t.Errorf("authorization = %q, want the client's header", got)
	}
	for _, key := range []string{"x-actor", "grpc-metadata-x-actor", "cookie", "grpcgateway-cookie"} {
		if got := md.Get(key); len(got) != 0 {
			t.Errorf("%s = %q, want it dropped", key, got)
		}
	}
}

func TestAPIMetadataStaysBehindTheGateway(t *testing.T) {
	type metadataCase struct {
		err        error
		wantStatus int
	}

	tests := map[string]metadataCase{
		"success": {wantStatus: http.StatusOK},
		"error":   {err: status.Error(codes.Internal, "boom"), wantStatus: http.StatusInternalServerError},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			url := startGateway(t, config{apiTarget: startAPI(t, &stubAPI{err: tc.err, leak: true}), timeout: 5 * time.Second})
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, url+"/v1/greeting", nil)
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("TE", "trailers") // asks grpc-gateway for trailers

			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = resp.Body.Close() }()
			if _, err := io.Copy(io.Discard, resp.Body); err != nil {
				t.Fatal(err)
			}

			if resp.StatusCode != tc.wantStatus {
				t.Errorf("status = %d, want %d", resp.StatusCode, tc.wantStatus)
			}
			for _, h := range []http.Header{resp.Header, resp.Trailer} {
				for key := range h {
					if strings.HasPrefix(key, "Grpc-") {
						t.Errorf("response carries %s: %q", key, h.Get(key))
					}
				}
			}
		})
	}
}

func TestAPIDownIsGeneric(t *testing.T) {
	// A port that was just freed: nothing listens on it.
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	target := lis.Addr().String()
	_ = lis.Close()
	url := startGateway(t, config{apiTarget: target, timeout: 5 * time.Second})

	code, msg := do(t, http.MethodGet, url+"/v1/greeting", nil, "")

	if code != http.StatusServiceUnavailable || msg != "Service Unavailable" {
		t.Errorf("got %d %q, want 503 %q", code, msg, "Service Unavailable")
	}
}
