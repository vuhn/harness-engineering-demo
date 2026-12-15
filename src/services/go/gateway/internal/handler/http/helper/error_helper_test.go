package helper_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/vuhn/harness-engineering-demo/gateway/internal/handler/http/helper"
)

func TestHandleError(t *testing.T) {
	type errorCase struct {
		err        error
		wantStatus int
		wantMsg    string
	}

	tests := map[string]errorCase{
		"invalid argument keeps message": {err: status.Error(codes.InvalidArgument, "invalid input"), wantStatus: http.StatusBadRequest, wantMsg: "invalid input"},
		"permission denied":              {err: status.Error(codes.PermissionDenied, "permission denied"), wantStatus: http.StatusForbidden, wantMsg: "permission denied"},
		"aborted":                        {err: status.Error(codes.Aborted, "version conflict"), wantStatus: http.StatusConflict, wantMsg: "version conflict"},
		"internal is generic":            {err: status.Error(codes.Internal, "db password"), wantStatus: http.StatusInternalServerError, wantMsg: "Internal Server Error"},
		"unavailable is generic":         {err: status.Error(codes.Unavailable, "dial 10.0.0.1:50051"), wantStatus: http.StatusServiceUnavailable, wantMsg: "Service Unavailable"},
		"deadline is generic":            {err: status.Error(codes.DeadlineExceeded, "slow"), wantStatus: http.StatusGatewayTimeout, wantMsg: "Gateway Timeout"},
		"plain error is generic":         {err: errors.New("secret"), wantStatus: http.StatusInternalServerError, wantMsg: "Internal Server Error"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/v1/platform/tenants", nil)

			helper.HandleError(context.Background(), runtime.NewServeMux(), &runtime.JSONPb{}, rec, req, tc.err)

			var body struct {
				Message string `json:"message"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if rec.Code != tc.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
			if body.Message != tc.wantMsg {
				t.Errorf("message = %q, want %q", body.Message, tc.wantMsg)
			}
		})
	}
}
