package interceptor_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/vuhn/harness-engineering-demo/api/handler/interceptor"
	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
)

func TestErrorInterceptor(t *testing.T) {
	type interceptorCase struct {
		method   string
		err      error
		wantCode codes.Code
		// wantMsg is the exact status message, so no other text can reach the caller.
		wantMsg    string
		wantLogged bool
	}

	const method, health = "/s/M", "/grpc.health.v1.Health/Check"
	denied := status.Error(codes.PermissionDenied, "secret of a dependency")
	tests := map[string]interceptorCase{
		"no error": {method: method, wantCode: codes.OK},
		"app error": {
			method: method, err: apperror.ErrUnavailable.WithCause(errors.New("dial 10.0.0.1")),
			wantCode: codes.Unavailable, wantMsg: "unavailable", wantLogged: true,
		},
		"app error with a cause is logged": {
			method: method, err: fmt.Errorf("load: %w", apperror.ErrInternal.WithCause(errors.New("boom"))),
			wantCode: codes.Internal, wantMsg: "internal error", wantLogged: true,
		},
		"wrapped app error drops the wrapper's text": {
			method: method, err: fmt.Errorf("token x: %w", apperror.ErrInvalidCredentials),
			wantCode: codes.Unauthenticated, wantMsg: "invalid username or password",
		},
		"a status of a dependency is internal": {
			method: method, err: denied, wantCode: codes.Internal, wantMsg: "internal error", wantLogged: true,
		},
		"health keeps its status": {
			method: health, err: status.Error(codes.NotFound, "unknown service"),
			wantCode: codes.NotFound, wantMsg: "unknown service",
		},
		"unimplemented stays, without its text": {
			method: method, err: status.Error(codes.Unimplemented, "secret"),
			wantCode: codes.Unimplemented, wantMsg: "unimplemented",
		},
		"a dependency's unimplemented is internal": {
			method: method, err: fmt.Errorf("call: %w", status.Error(codes.Unimplemented, "secret")),
			wantCode: codes.Internal, wantMsg: "internal error", wantLogged: true,
		},
		"unknown error is generic and logged": {
			method: method, err: errors.New("db password leaked"),
			wantCode: codes.Internal, wantMsg: "internal error", wantLogged: true,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var logs bytes.Buffer
			intercept := interceptor.ErrorInterceptor(slog.New(slog.NewTextHandler(&logs, nil)))

			_, err := intercept(context.Background(), nil, &grpc.UnaryServerInfo{FullMethod: tc.method},
				func(context.Context, any) (any, error) { return nil, tc.err })

			st := status.Convert(err)
			logged := strings.Contains(logs.String(), "method="+tc.method)
			if st.Code() != tc.wantCode || st.Message() != tc.wantMsg || logged != tc.wantLogged {
				t.Errorf("got %v %q logged=%v, want %v %q logged=%v",
					st.Code(), st.Message(), logged, tc.wantCode, tc.wantMsg, tc.wantLogged)
			}
		})
	}
}
