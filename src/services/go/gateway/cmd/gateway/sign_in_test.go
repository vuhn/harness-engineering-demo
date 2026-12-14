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

// stubAuth stands in for api's AuthService and records what reached it.
type stubAuth struct {
	apiv1.UnimplementedAuthServiceServer
	err error

	mu        sync.Mutex
	calls     int
	username  string
	password  string
	forwarded []string
}

func (s *stubAuth) SignIn(ctx context.Context, req *apiv1.SignInRequest) (*apiv1.SignInResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls++
	s.username, s.password = req.GetUsername(), req.GetPassword()
	s.forwarded = metadata.ValueFromIncomingContext(ctx, "x-forwarded-for")
	if s.err != nil {
		return nil, s.err
	}
	return &apiv1.SignInResponse{AccessToken: "token-1", ExpiresIn: 3600}, nil
}

func startAuth(t *testing.T, stub *stubAuth) string {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := grpc.NewServer()
	apiv1.RegisterAuthServiceServer(srv, stub)
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)
	return startGateway(t, config{apiTarget: lis.Addr().String(), timeout: 5 * time.Second})
}

// post sends body to the sign-in route and returns the status and the JSON answer.
func post(t *testing.T, url, body string, chunked bool) (int, map[string]any) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var reader io.Reader = strings.NewReader(body)
	if chunked {
		reader = io.MultiReader(reader) // hides the length
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url+"/v1/auth/login", reader)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Forwarded-For", "9.9.9.9")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	answer := map[string]any{}
	if err := json.NewDecoder(resp.Body).Decode(&answer); err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, answer
}

func TestSignInEndToEnd(t *testing.T) {
	type signInCase struct {
		apiErr     error
		body       string
		chunked    bool
		wantStatus int
		// wantMsg is the message of an error answer
		wantMsg   string
		wantToken any
		wantCalls int
	}

	const body = `{"username":"admin","password":"pw"}`
	const max = 1 << 20
	tests := map[string]signInCase{
		"ok": {body: body, wantStatus: http.StatusOK, wantToken: "token-1", wantCalls: 1},
		"refused": {apiErr: status.Error(codes.Unauthenticated, "invalid username or password"), body: body,
			wantStatus: http.StatusUnauthorized, wantMsg: "invalid username or password", wantCalls: 1},
		"limited": {apiErr: status.Error(codes.ResourceExhausted, "too many attempts"), body: body,
			wantStatus: http.StatusTooManyRequests, wantMsg: "too many attempts", wantCalls: 1},
		"store down is generic": {apiErr: status.Error(codes.Unavailable, "dial 10.0.0.9"), body: body,
			wantStatus: http.StatusServiceUnavailable, wantMsg: "Service Unavailable", wantCalls: 1},
		"a body of the largest size": {body: body + strings.Repeat(" ", max-len(body)),
			wantStatus: http.StatusOK, wantToken: "token-1", wantCalls: 1},
		"a body over 1 MiB": {body: body + strings.Repeat(" ", max-len(body)+1),
			wantStatus: http.StatusRequestEntityTooLarge, wantMsg: "Request Entity Too Large"},
		"a chunked body over 1 MiB": {body: body + strings.Repeat(" ", max), chunked: true,
			wantStatus: http.StatusRequestEntityTooLarge, wantMsg: "Request Entity Too Large"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			stub := &stubAuth{err: tc.apiErr}

			code, answer := post(t, startAuth(t, stub), tc.body, tc.chunked)

			if code != tc.wantStatus {
				t.Errorf("status = %d, want %d", code, tc.wantStatus)
			}
			if msg, _ := answer["message"].(string); msg != tc.wantMsg {
				t.Errorf("message = %q, want %q", msg, tc.wantMsg)
			}
			// the proto field names, not accessToken
			if answer["access_token"] != tc.wantToken {
				t.Errorf("answer = %v, want access_token %v", answer, tc.wantToken)
			}
			stub.mu.Lock()
			defer stub.mu.Unlock()
			if stub.calls != tc.wantCalls {
				t.Errorf("calls to api = %d, want %d", stub.calls, tc.wantCalls)
			}
		})
	}
}

// api counts failed sign-ins by the last forwarded address, which must be the
// one the gateway saw and not the client's own word.
func TestSignInReachesAPIWithTheClientAddress(t *testing.T) {
	stub := &stubAuth{}

	post(t, startAuth(t, stub), `{"username":"admin","password":"pw"}`, false)

	stub.mu.Lock()
	defer stub.mu.Unlock()
	if stub.username != "admin" || stub.password != "pw" {
		t.Errorf("api got %q %q", stub.username, stub.password)
	}
	if len(stub.forwarded) != 1 || stub.forwarded[0] != "9.9.9.9, 127.0.0.1" {
		t.Errorf("x-forwarded-for = %q, want the gateway's address last", stub.forwarded)
	}
}
