package interceptor

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"maps"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
)

// records decodes what a JSON logger wrote, without the time of each record.
func records(t *testing.T, buf *bytes.Buffer) []map[string]any {
	t.Helper()
	var out []map[string]any
	decoder := json.NewDecoder(buf)
	for decoder.More() {
		record := map[string]any{}
		if err := decoder.Decode(&record); err != nil {
			t.Fatal(err)
		}
		delete(record, "time")
		out = append(out, record)
	}
	return out
}

func TestRequestLogInterceptor(t *testing.T) {
	type requestCase struct {
		md     metadata.MD
		method string
		want   map[string]any // nil when nothing is logged
	}

	const method = "/vuhn.demo.api.v1.AuthService/SignIn"
	received := func(extra map[string]any) map[string]any {
		record := map[string]any{"level": "INFO", "msg": "request received", "method": method, "client_ip": "", "request_id": "req-1"}
		maps.Copy(record, extra)
		return record
	}
	tests := map[string]requestCase{
		"logs the ids as claimed": {
			md: metadata.Pairs("x-request-id", "req-1", "x-tenant-id", "tenant-1", "x-user-id", "user-1",
				"x-item-id", "doc:1", "x-forwarded-for", "203.0.113.7"),
			method: method,
			want: received(map[string]any{"client_ip": "203.0.113.7", "claimed_tenant_id": "tenant-1",
				"claimed_user_id": "user-1", "claimed_item_id": "doc:1"}),
		},
		"leaves out missing ids": {md: metadata.Pairs("x-request-id", "req-1"), method: method, want: received(nil)},
		"never logs other metadata": {
			md: metadata.Pairs("x-request-id", "req-1", "authorization", "Bearer secret"), method: method, want: received(nil),
		},
		"drops an id that is not a plain token": {
			md: metadata.Pairs("x-request-id", "req-1", "x-tenant-id", "a b", "x-user-id", "line\tbreak",
				"x-item-id", strings.Repeat("a", maxIDLength+1)),
			method: method,
			want:   received(nil),
		},
		"drops a repeated id": {
			md: metadata.Pairs("x-request-id", "req-1", "x-user-id", "a", "x-user-id", "b"), method: method, want: received(nil),
		},
		"skips health checks": {md: metadata.Pairs("x-request-id", "req-1"), method: "/grpc.health.v1.Health/Check"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var buf bytes.Buffer
			log := slog.New(NewRequestIDHandler(slog.NewJSONHandler(&buf, nil)))
			called := 0

			_, err := RequestLogInterceptor(log)(metadata.NewIncomingContext(context.Background(), tc.md), nil,
				&grpc.UnaryServerInfo{FullMethod: tc.method},
				func(context.Context, any) (any, error) { called++; return nil, nil })

			if err != nil || called != 1 {
				t.Errorf("err = %v, handler calls = %d, want nil and 1", err, called)
			}
			var want []map[string]any
			if tc.want != nil {
				want = []map[string]any{tc.want}
			}
			assertRecords(t, records(t, &buf), want)
		})
	}
}

func TestRequestLogInterceptorMakesARequestID(t *testing.T) {
	type idCase struct {
		md metadata.MD
	}

	tests := map[string]idCase{
		"none sent":     {md: metadata.MD{}},
		"an unsafe one": {md: metadata.Pairs("x-request-id", "not a token")},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var buf bytes.Buffer
			log := slog.New(NewRequestIDHandler(slog.NewJSONHandler(&buf, nil)))

			_, _ = RequestLogInterceptor(log)(metadata.NewIncomingContext(context.Background(), tc.md), nil,
				&grpc.UnaryServerInfo{FullMethod: "/s/M"},
				func(ctx context.Context, _ any) (any, error) {
					// a logger made with With keeps the id
					log.With("layer", "service").InfoContext(ctx, "inside")
					return nil, nil
				})

			got := records(t, &buf)
			if len(got) != 2 {
				t.Fatalf("records = %v, want two", got)
			}
			id, _ := got[0]["request_id"].(string)
			if len(id) != 26 || got[1]["request_id"] != id {
				t.Errorf("request ids = %q and %v, want the same new one", id, got[1]["request_id"])
			}
		})
	}
}

func TestResponseLogInterceptor(t *testing.T) {
	type responseCase struct {
		method string
		err    error
		want   map[string]any // nil when nothing is logged
	}

	const method = "/s/M"
	completed := func(level, code string, extra map[string]any) map[string]any {
		record := map[string]any{"level": level, "msg": "request completed", "method": method, "code": code, "duration_ms": 1.5}
		maps.Copy(record, extra)
		return record
	}
	tests := map[string]responseCase{
		"success":      {method: method, want: completed("INFO", "OK", nil)},
		"caller error": {method: method, err: apperror.ErrInvalidCredentials.GRPCStatus().Err(), want: completed("INFO", "Unauthenticated", map[string]any{"error_code": "invalid_credentials"})},
		"refusal":      {method: method, err: apperror.ErrPermissionDenied.GRPCStatus().Err(), want: completed("WARN", "PermissionDenied", map[string]any{"error_code": "permission_denied"})},
		"server error": {method: method, err: apperror.ErrInternal.GRPCStatus().Err(), want: completed("ERROR", "Internal", map[string]any{"error_code": "internal_error"})},
		"no error code, no message": {
			method: method, err: status.Error(codes.Unavailable, "secret text"), want: completed("ERROR", "Unavailable", nil),
		},
		"plain error":         {method: method, err: errors.New("secret text"), want: completed("ERROR", "Unknown", nil)},
		"skips health checks": {method: "/grpc.health.v1.Health/Check"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var buf bytes.Buffer
			clock := time.Unix(0, 0)
			now := func() time.Time { current := clock; clock = clock.Add(1500 * time.Microsecond); return current }

			resp, err := ResponseLogInterceptor(slog.New(slog.NewJSONHandler(&buf, nil)), now)(context.Background(), nil,
				&grpc.UnaryServerInfo{FullMethod: tc.method},
				func(context.Context, any) (any, error) { return "resp", tc.err })

			if resp != "resp" || !errors.Is(err, tc.err) {
				t.Errorf("answer = %v, %v, want it unchanged", resp, err)
			}
			var want []map[string]any
			if tc.want != nil {
				want = []map[string]any{tc.want}
			}
			assertRecords(t, records(t, &buf), want)
		})
	}
}

func assertRecords(t *testing.T, got, want []map[string]any) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("records = %v, want %v", got, want)
	}
	for i := range want {
		if !maps.Equal(got[i], want[i]) {
			t.Errorf("record = %v, want %v", got[i], want[i])
		}
	}
}
