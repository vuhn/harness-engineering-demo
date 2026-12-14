// Package httphandler is the REST delivery layer of the gateway. It routes to
// the generated grpc-gateway handlers and holds no business rules.
package httphandler

import (
	"context"
	"net/http"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"

	"github.com/vuhn/harness-engineering-demo/gateway/handler/http/helper"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

// New returns the gateway's HTTP handler. api is the connection to the api
// service and timeout bounds every call made to it.
func New(ctx context.Context, api *grpc.ClientConn, timeout time.Duration) (http.Handler, error) {
	routes := runtime.NewServeMux(
		runtime.WithErrorHandler(helper.HandleError),
		runtime.WithIncomingHeaderMatcher(helper.DropHeader),
		// The api service's response metadata stays behind the gateway.
		runtime.WithOutgoingHeaderMatcher(helper.DropHeader),
		runtime.WithOutgoingTrailerMatcher(helper.DropHeader),
		// Without it a form POST also reaches the GET routes.
		runtime.WithDisablePathLengthFallback(),
	)
	if err := apiv1.RegisterGreetingServiceHandler(ctx, routes, api); err != nil {
		return nil, err
	}

	mux := http.NewServeMux()
	// Liveness only: it does not call the api service.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.Handle("/", helper.WithTimeout(routes, timeout))
	return mux, nil
}
