package grpchandler_test

import (
	"context"
	"log/slog"

	"google.golang.org/grpc"

	"github.com/vuhn/harness-engineering-demo/api/internal/handler/interceptor"
)

// answered calls a unary method behind the server's error interceptor, so a test
// sees what a caller would.
func answered[Req, Resp any](req *Req, method func(context.Context, *Req) (*Resp, error)) (*Resp, error) {
	resp, err := interceptor.ErrorInterceptor(slog.New(slog.DiscardHandler))(context.Background(), req, &grpc.UnaryServerInfo{},
		func(ctx context.Context, r any) (any, error) { return method(ctx, r.(*Req)) })
	typed, _ := resp.(*Resp)
	return typed, err
}
