package main

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const tenantsPath = "/v1/platform/tenants"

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

// The behaviour of every route, shown on the tenant routes.
func TestEveryRouteEndToEnd(t *testing.T) {
	type e2eCase struct {
		stub       *adminStub
		method     string
		path       string
		wantStatus int
		wantMsg    string
		wantCall   bool // whether api was called
	}

	tests := map[string]e2eCase{
		"slow api": {stub: &adminStub{block: true}, method: http.MethodGet, path: tenantsPath,
			wantCall: true, wantStatus: http.StatusGatewayTimeout, wantMsg: "Gateway Timeout"},
		"form post does not reach a get route": {stub: &adminStub{}, method: http.MethodPost, path: tenantsPath + "/t1",
			wantStatus: http.StatusNotImplemented, wantMsg: "Not Implemented"},
		"the demo greeting is gone": {stub: &adminStub{}, method: http.MethodGet, path: "/v1/greeting",
			wantStatus: http.StatusNotFound, wantMsg: "Not Found"},
		"unknown route": {stub: &adminStub{}, method: http.MethodGet, path: "/v1/nope",
			wantStatus: http.StatusNotFound, wantMsg: "Not Found"},
		"health": {stub: &adminStub{}, method: http.MethodGet, path: "/healthz", wantStatus: http.StatusOK},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			url := startGateway(t, config{apiTarget: startAdminAPI(t, tc.stub), timeout: 500 * time.Millisecond})

			code, msg := do(t, tc.method, url+tc.path, map[string]string{"Content-Type": "application/x-www-form-urlencoded"}, "")

			if code != tc.wantStatus {
				t.Errorf("status = %d, want %d", code, tc.wantStatus)
			}
			if msg != tc.wantMsg {
				t.Errorf("message = %q, want %q", msg, tc.wantMsg)
			}
			if call, _ := tc.stub.seen(); (call != "") != tc.wantCall {
				t.Errorf("call to api = %q, want one: %v", call, tc.wantCall)
			}
		})
	}
}

func TestOnlyAuthorizationIsForwarded(t *testing.T) {
	stub := &adminStub{}
	url := startGateway(t, config{apiTarget: startAdminAPI(t, stub), timeout: 5 * time.Second})

	code, _ := do(t, http.MethodGet, url+tenantsPath, map[string]string{
		"Authorization":         "Bearer token-1",
		"Grpc-Metadata-X-Actor": "intruder",
		"Cookie":                "session=1",
	}, "")

	if code != http.StatusOK {
		t.Fatalf("status = %d, want 200", code)
	}
	_, md := stub.seen()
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
			url := startGateway(t, config{apiTarget: startAdminAPI(t, &adminStub{err: tc.err, leak: true}), timeout: 5 * time.Second})
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, url+tenantsPath, nil)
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

	code, msg := do(t, http.MethodGet, url+tenantsPath, nil, "")

	if code != http.StatusServiceUnavailable || msg != "Service Unavailable" {
		t.Errorf("got %d %q, want 503 %q", code, msg, "Service Unavailable")
	}
}
