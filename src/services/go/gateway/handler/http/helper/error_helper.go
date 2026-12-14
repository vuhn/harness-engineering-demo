// Package helper holds the plumbing shared by the gateway's HTTP handlers.
package helper

import (
	"context"
	"log"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	// registers the error detail of api, so an error code can be written as JSON
	_ "google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/status"
)

// HandleError writes a gRPC error as a JSON response. A 5xx carries only the
// status text, so dial errors and internal addresses never reach the client;
// the cause is logged.
func HandleError(ctx context.Context, mux *runtime.ServeMux, m runtime.Marshaler, w http.ResponseWriter, r *http.Request, err error) {
	st := status.Convert(err)
	if code := runtime.HTTPStatusFromCode(st.Code()); code >= http.StatusInternalServerError {
		log.Printf("%s %q: %v", r.Method, r.URL.Path, err)
		err = status.Error(st.Code(), http.StatusText(code))
	}
	runtime.DefaultHTTPErrorHandler(ctx, mux, m, w, r, err)
}
