// Package httphandler is the REST delivery layer of the gateway. It routes to
// the generated grpc-gateway handlers and holds no business rules.
package httphandler

import (
	"context"
	"net/http"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/encoding/protojson"

	"github.com/vuhn/harness-engineering-demo/gateway/internal/handler/http/helper"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

// the largest request body accepted
const maxBodyBytes = 1 << 20

// Registration adds a set of routes that forward to the api service.
type Registration func(ctx context.Context, routes *runtime.ServeMux, api *grpc.ClientConn) error

// New returns the gateway's HTTP handler. api is the connection to the api
// service and timeout bounds every call made to it. more adds the routes the
// router does not know of itself.
func New(ctx context.Context, api *grpc.ClientConn, timeout time.Duration, more ...Registration) (http.Handler, error) {
	routes := runtime.NewServeMux(
		// REST JSON uses the proto field names; the rest are grpc-gateway's defaults.
		runtime.WithMarshalerOption(runtime.MIMEWildcard, &runtime.HTTPBodyMarshaler{Marshaler: &runtime.JSONPb{
			MarshalOptions:   protojson.MarshalOptions{UseProtoNames: true, EmitUnpopulated: true},
			UnmarshalOptions: protojson.UnmarshalOptions{DiscardUnknown: true},
		}}),
		runtime.WithErrorHandler(helper.HandleError),
		runtime.WithIncomingHeaderMatcher(helper.DropHeader),
		// The api service's response metadata stays behind the gateway.
		runtime.WithOutgoingHeaderMatcher(helper.DropHeader),
		runtime.WithOutgoingTrailerMatcher(helper.DropHeader),
		// Without it a form POST also reaches the GET routes.
		runtime.WithDisablePathLengthFallback(),
	)
	core := []Registration{
		apiv1.RegisterAuthServiceHandler,
		// inside a tenant; one that api does not serve yet answers 501
		apiv1.RegisterTenantServiceHandler,
		apiv1.RegisterMemberServiceHandler,
		apiv1.RegisterRoleServiceHandler,
		apiv1.RegisterFolderServiceHandler,
		apiv1.RegisterUploadServiceHandler,
		apiv1.RegisterDocumentServiceHandler,
		apiv1.RegisterCommentServiceHandler,
	}
	for _, register := range append(core, more...) {
		if err := register(ctx, routes, api); err != nil {
			return nil, err
		}
	}

	mux := http.NewServeMux()
	// Liveness only: it does not call the api service.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.Handle("/", helper.WithTimeout(routes, timeout))
	return helper.LimitBody(mux, maxBodyBytes), nil
}
