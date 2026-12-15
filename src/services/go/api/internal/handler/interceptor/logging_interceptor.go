package interceptor

import (
	"context"
	"crypto/rand"
	"log/slog"
	"strings"
	"time"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/helper"
)

// The metadata keys the request log reads.
const (
	requestIDKey = "x-request-id"
	tenantIDKey  = "x-tenant-id"
	userIDKey    = "x-user-id"
	itemIDKey    = "x-item-id"
)

// the longest id taken from a client, in bytes
const maxIDLength = 128

type requestIDContextKey struct{}

// RequestLogInterceptor logs who calls what, before the call runs, and gives the
// call a request id: the client's x-request-id when it is a plain token, else a
// new one. The id is answered in the x-request-id header and is on every record
// NewRequestIDHandler writes with the context of the call. Health checks are not
// logged.
//
// The tenant, user and item ids are what the client says, verified by nobody, so
// they are logged as claimed_* and must never decide access. No payload and no
// other metadata is logged: they carry passwords and tokens.
func RequestLogInterceptor(log *slog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if strings.HasPrefix(info.FullMethod, healthMethods) {
			return handler(ctx, req)
		}
		id := metadataID(ctx, requestIDKey)
		if id == "" {
			id = rand.Text()
		}
		ctx = context.WithValue(ctx, requestIDContextKey{}, id)
		// fails only outside a server, where there is nobody to answer
		_ = grpc.SetHeader(ctx, metadata.Pairs(requestIDKey, id))

		attrs := []slog.Attr{
			slog.String("method", info.FullMethod),
			slog.String("client_ip", helper.ClientAddress(ctx)),
		}
		for _, claimed := range []struct{ name, key string }{
			{"claimed_tenant_id", tenantIDKey},
			{"claimed_user_id", userIDKey},
			{"claimed_item_id", itemIDKey},
		} {
			if v := metadataID(ctx, claimed.key); v != "" {
				attrs = append(attrs, slog.String(claimed.name, v))
			}
		}
		log.LogAttrs(ctx, slog.LevelInfo, "request received", attrs...)
		return handler(ctx, req)
	}
}

// ResponseLogInterceptor logs how a call ended and how long it took. It must be
// outside ErrorInterceptor in the chain, to see the status the caller gets. The
// cause of a failure is logged where it happens, not here. Health checks are not
// logged.
func ResponseLogInterceptor(log *slog.Logger, now func() time.Time) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if strings.HasPrefix(info.FullMethod, healthMethods) {
			return handler(ctx, req)
		}
		start := now()
		resp, err := handler(ctx, req)
		elapsed := now().Sub(start)

		st := status.Convert(err)
		attrs := []slog.Attr{
			slog.String("method", info.FullMethod),
			slog.String("code", st.Code().String()),
			slog.Float64("duration_ms", float64(elapsed)/float64(time.Millisecond)),
		}
		for _, detail := range st.Details() {
			if errorInfo, ok := detail.(*errdetails.ErrorInfo); ok {
				attrs = append(attrs, slog.String("error_code", errorInfo.GetReason()))
			}
		}
		log.LogAttrs(ctx, levelOf(st.Code()), "request completed", attrs...)
		return resp, err
	}
}

// levelOf keeps Error for the failures of the server, so that an alert on it is
// not raised by what a caller sends. Warn is for what is worth watching in
// numbers.
func levelOf(code codes.Code) slog.Level {
	switch code {
	case codes.OK, codes.Canceled, codes.InvalidArgument, codes.NotFound, codes.AlreadyExists, codes.Unauthenticated:
		return slog.LevelInfo
	case codes.PermissionDenied, codes.ResourceExhausted, codes.FailedPrecondition, codes.Aborted,
		codes.OutOfRange, codes.DeadlineExceeded, codes.Unimplemented:
		return slog.LevelWarn
	default:
		return slog.LevelError
	}
}

// metadataID is the value of an id in the incoming metadata, or "" when it is
// missing, repeated or not a plain token. A client's text is not logged as it
// comes: it could be huge or be a secret sent in the wrong place.
func metadataID(ctx context.Context, key string) string {
	values := metadata.ValueFromIncomingContext(ctx, key)
	if len(values) != 1 || len(values[0]) > maxIDLength {
		return ""
	}
	for _, r := range values[0] {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', strings.ContainsRune("-_.:", r):
		default:
			return ""
		}
	}
	return values[0]
}

// requestIDHandler adds the request id of the context to every record.
type requestIDHandler struct{ slog.Handler }

// NewRequestIDHandler wraps next so that what is logged during a call, by any
// layer that passes the context on, carries its request_id.
func NewRequestIDHandler(next slog.Handler) slog.Handler { return requestIDHandler{next} }

// Handle implements slog.Handler.
func (h requestIDHandler) Handle(ctx context.Context, record slog.Record) error {
	if id, ok := ctx.Value(requestIDContextKey{}).(string); ok {
		record.AddAttrs(slog.String("request_id", id))
	}
	return h.Handler.Handle(ctx, record)
}

// WithAttrs implements slog.Handler.
func (h requestIDHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return requestIDHandler{h.Handler.WithAttrs(attrs)}
}

// WithGroup implements slog.Handler.
func (h requestIDHandler) WithGroup(name string) slog.Handler {
	return requestIDHandler{h.Handler.WithGroup(name)}
}
