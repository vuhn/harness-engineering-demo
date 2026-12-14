package main

import (
	"context"
	"log/slog"
	"net"
	"testing"

	"go.uber.org/mock/gomock"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	gatewaymocks "github.com/vuhn/harness-engineering-demo/api/domain/gateway/mocks"
	"github.com/vuhn/harness-engineering-demo/api/service"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

// A refused sign-in reaches a real client with the message and the error code,
// and without the text of anything inside the server. The last answer comes from
// a wrapped error, so it fails when the error interceptor is not registered.
func TestServerAnswersWithAnErrorCode(t *testing.T) {
	users := gatewaymocks.NewMockUserRepository(gomock.NewController(t))
	users.EXPECT().FindUser(gomock.Any(), "nobody").Return(nil, nil).Times(service.SignInFailureLimit)
	srv, err := newServer(config{tokenSecret: "0123456789012345678901234567890123"}, users, slog.New(slog.DiscardHandler))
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
