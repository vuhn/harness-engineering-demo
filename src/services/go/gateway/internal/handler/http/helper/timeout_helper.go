package helper

import (
	"context"
	"net/http"
	"time"
)

// WithTimeout puts a deadline on the request context, which the gRPC call
// inherits. A client's Grpc-Timeout header can shorten it, never extend it.
func WithTimeout(next http.Handler, timeout time.Duration) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
