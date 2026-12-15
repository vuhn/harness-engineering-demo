package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"slices"
	"strings"
	"testing"

	"go.uber.org/mock/gomock"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	gatewaymocks "github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/service"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

// serveInMemory serves newServer in memory and returns a connection to it.
func serveInMemory(t *testing.T, users gateway.UserRepository, logger *slog.Logger) *grpc.ClientConn {
	t.Helper()
	srv, err := newServer(config{tokenSecret: "0123456789012345678901234567890123"}, stores{users: users}, logger)
	if err != nil {
		t.Fatal(err)
	}
	listener := bufconn.Listen(1 << 20)
	go func() { _ = srv.Serve(listener) }()
	t.Cleanup(srv.Stop)
	conn, err := grpc.NewClient("passthrough:///api", grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

// A call through a real client is logged when it arrives and when it ends, and
// its failure once, with where it came from, all under one request id. It fails when an
// interceptor or the log handler is not wired, or the chain is out of order.
func TestServerLogsACall(t *testing.T) {
	users := gatewaymocks.NewMockUserRepository(gomock.NewController(t))
	users.EXPECT().FindUser(gomock.Any(), "nobody").Return(nil, errors.New("database down"))
	var buf bytes.Buffer
	conn := serveInMemory(t, users, slog.New(slog.NewJSONHandler(&buf, nil)))

	var header metadata.MD
	ctx := metadata.AppendToOutgoingContext(context.Background(), "x-request-id", "req-1", "x-tenant-id", "tenant-1")
	_, err := apiv1.NewAuthServiceClient(conn).SignIn(ctx,
		&apiv1.SignInRequest{Username: "nobody", Password: "the-password"}, grpc.Header(&header))

	if status.Code(err) != codes.Unavailable {
		t.Errorf("code = %v, want Unavailable", status.Code(err))
	}
	if got := header.Get("x-request-id"); len(got) != 1 || got[0] != "req-1" {
		t.Errorf("x-request-id header = %v, want req-1", got)
	}
	if strings.Contains(buf.String(), "the-password") {
		t.Errorf("the password is in the log: %s", buf.String())
	}
	var messages []string
	decoder := json.NewDecoder(&buf)
	for decoder.More() {
		record := map[string]any{}
		if err := decoder.Decode(&record); err != nil {
			t.Fatal(err)
		}
		if record["request_id"] != "req-1" {
			t.Errorf("record %v has no request id", record)
		}
		if record["msg"] == "request completed" && record["code"] != "Unavailable" {
			t.Errorf("logged code = %v, want Unavailable", record["code"])
		}
		if record["msg"] == "request failed" {
			cause, origin := fmt.Sprint(record["error"]), fmt.Sprint(record["origin"])
			if !strings.Contains(cause, "sign in: find user: database down") || !strings.HasPrefix(origin, "internal/service/sign_in.go:") {
				t.Errorf("failure record has error %q and origin %q", cause, origin)
			}
		}
		messages = append(messages, fmt.Sprint(record["msg"]))
	}
	want := []string{"request received", "request failed", "request completed"}
	if !slices.Equal(messages, want) {
		t.Errorf("messages = %q, want %q", messages, want)
	}
}

// A refused sign-in reaches a real client with the message and the error code,
// and without the text of anything inside the server. The last answer comes from
// a wrapped error, so it fails when the error interceptor is not registered.
func TestServerAnswersWithAnErrorCode(t *testing.T) {
	users := gatewaymocks.NewMockUserRepository(gomock.NewController(t))
	users.EXPECT().FindUser(gomock.Any(), "nobody").Return(nil, nil).Times(service.SignInFailureLimit)
	conn := serveInMemory(t, users, slog.New(slog.DiscardHandler))

	client := apiv1.NewAuthServiceClient(conn)
	signIn := func() *status.Status {
		_, err := client.SignIn(context.Background(), &apiv1.SignInRequest{Username: "nobody", Password: "pw"})
		return status.Convert(err)
	}
	for range service.SignInFailureLimit {
		assertRefusal(t, signIn(), codes.Unauthenticated, "invalid username or password", "invalid_credentials")
	}
	assertRefusal(t, signIn(), codes.ResourceExhausted, "too many attempts", "too_many_attempts")
}

func assertRefusal(t *testing.T, st *status.Status, code codes.Code, message, reason string) {
	t.Helper()
	if st.Code() != code || st.Message() != message {
		t.Errorf("status = %v %q, want %v %q", st.Code(), st.Message(), code, message)
	}
	details := st.Details()
	if len(details) != 1 {
		t.Fatalf("details = %v, want one", details)
	}
	if info, ok := details[0].(*errdetails.ErrorInfo); !ok || info.GetReason() != reason || info.GetDomain() != "api" {
		t.Errorf("detail = %v, want reason %q", details[0], reason)
	}
}
