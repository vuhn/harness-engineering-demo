// Package interceptor holds the gRPC server interceptors: the middleware that runs
// around every call, before and after its handler.
package interceptor

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
)

// healthMethods prefixes the methods of the health service of grpc-go.
var healthMethods = "/" + healthpb.Health_ServiceDesc.ServiceName + "/"

// ErrorInterceptor makes handler errors safe to answer with, so handlers return
// them as they are. It is the one place a failure is logged. An AppError answers
// with its own status, without the text of anything that wraps it; one that has a
// cause is logged with it and with where it was added, at the level the response
// log gives its status, and one without a cause is a refusal, left to the
// response log. A failure that comes from the caller giving up the call is not one
// of the server: it is logged at Info and answered as canceled. The health service keeps its own statuses, and an
// unimplemented method stays unimplemented. Any other error, a gRPC status of a
// dependency included, is logged and answered as internal.
func ErrorInterceptor(log *slog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		resp, err := handler(ctx, req)
		if err == nil {
			return resp, nil
		}
		// both, so that a cancel from inside the server stays a failure
		if errors.Is(err, context.Canceled) && errors.Is(ctx.Err(), context.Canceled) {
			log.InfoContext(ctx, "call canceled by the caller", "method", info.FullMethod, "error", err)
			return nil, status.Error(codes.Canceled, "canceled")
		}
		var appErr *apperror.AppError
		if errors.As(err, &appErr) {
			if appErr.Unwrap() != nil {
				level := levelOf(appErr.GRPCStatus().Code())
				log.Log(ctx, level, "request failed", "method", info.FullMethod, "error", err,
					"origin", appErr.Origin(), "stack", appErr.Stack())
			}
			return nil, appErr.GRPCStatus().Err()
		}
		if strings.HasPrefix(info.FullMethod, healthMethods) {
			return nil, err
		}
		// the generated stubs answer this, unwrapped, for a method nobody wrote
		if st, ok := err.(interface{ GRPCStatus() *status.Status }); ok && st.GRPCStatus().Code() == codes.Unimplemented {
			return nil, status.Error(codes.Unimplemented, "unimplemented")
		}
		log.ErrorContext(ctx, "unclassified error", "method", info.FullMethod, "error", err)
		return nil, apperror.ErrInternal.GRPCStatus().Err()
	}
}
