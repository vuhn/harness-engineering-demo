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

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/handler/interceptor"
)

func TestErrorInterceptor(t *testing.T) {
	type interceptorCase struct {
		method   string
		canceled bool // the caller gave up the call
		err      error
		wantCode codes.Code
		// wantMsg is the exact status message, so no other text can reach the caller.
		wantMsg string
		// wantLevel is the level of the log record; empty for no log
		wantLevel string
	}

	gaveUp := apperror.ErrUnavailable.WithCause(fmt.Errorf("find user: %w", context.Canceled))
	const method, health = "/s/M", "/grpc.health.v1.Health/Check"
	denied := status.Error(codes.PermissionDenied, "secret of a dependency")
	tests := map[string]interceptorCase{
		"no error": {method: method, wantCode: codes.OK},
		"app error": {
			method: method, err: apperror.ErrUnavailable.WithCause(errors.New("dial 10.0.0.1")),
			wantCode: codes.Unavailable, wantMsg: "unavailable", wantLevel: "ERROR",
		},
		"app error with a cause is logged": {
			method: method, err: fmt.Errorf("load: %w", apperror.ErrInternal.WithCause(errors.New("boom"))),
			wantCode: codes.Internal, wantMsg: "internal error", wantLevel: "ERROR",
		},
		"a cause of a caller error is info": {
			method: method, err: apperror.ErrNotFound.WithCause(errors.New("boom")),
			wantCode: codes.NotFound, wantMsg: "not found", wantLevel: "INFO",
		},
		"a cause of a refusal is a warning": {
			method: method, err: apperror.ErrPermissionDenied.WithCause(errors.New("boom")),
			wantCode: codes.PermissionDenied, wantMsg: "permission denied", wantLevel: "WARN",
		},
		"the caller gave up": {
			method: method, canceled: true, err: gaveUp, wantCode: codes.Canceled, wantMsg: "canceled", wantLevel: "INFO",
		},
		"canceled inside the server is a failure": {
			method: method, err: gaveUp, wantCode: codes.Unavailable, wantMsg: "unavailable", wantLevel: "ERROR",
		},
		"a failure after the caller gave up stays one": {
			method: method, canceled: true, err: apperror.ErrUnavailable.WithCause(errors.New("boom")),
			wantCode: codes.Unavailable, wantMsg: "unavailable", wantLevel: "ERROR",
		},
		"wrapped app error drops the wrapper's text": {
			method: method, err: fmt.Errorf("token x: %w", apperror.ErrInvalidCredentials),
			wantCode: codes.Unauthenticated, wantMsg: "invalid username or password",
		},
		"a status of a dependency is internal": {
			method: method, err: denied, wantCode: codes.Internal, wantMsg: "internal error", wantLevel: "ERROR",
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
			wantCode: codes.Internal, wantMsg: "internal error", wantLevel: "ERROR",
		},
		"unknown error is generic and logged": {
			method: method, err: errors.New("db password leaked"),
			wantCode: codes.Internal, wantMsg: "internal error", wantLevel: "ERROR",
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var logs bytes.Buffer
			intercept := interceptor.ErrorInterceptor(slog.New(slog.NewTextHandler(&logs, nil)))

			ctx, cancel := context.WithCancel(context.Background())
			t.Cleanup(cancel)
			giveUp := map[bool]func(){true: cancel, false: func() {}}[tc.canceled]

			_, err := intercept(ctx, nil, &grpc.UnaryServerInfo{FullMethod: tc.method},
				func(context.Context, any) (any, error) { giveUp(); return nil, tc.err })

			st := status.Convert(err)
			_, after, _ := strings.Cut(logs.String(), "level=")
			level, _, _ := strings.Cut(after, " ")
			if st.Code() != tc.wantCode || st.Message() != tc.wantMsg || level != tc.wantLevel {
				t.Errorf("got %v %q level=%q, want %v %q level=%q",
					st.Code(), st.Message(), level, tc.wantCode, tc.wantMsg, tc.wantLevel)
			}
		})
	}
}
