package helper_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	spb "google.golang.org/genproto/googleapis/rpc/status"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/types/known/anypb"

	"github.com/vuhn/harness-engineering-demo/gateway/internal/handler/http/helper"
)

// The error code of api reaches the client. The detail is built from raw bytes:
// importing errdetails here would register the type and hide that the gateway
// does not.
func TestHandleErrorKeepsTheErrorCode(t *testing.T) {
	info := protowire.AppendString(protowire.AppendTag(nil, 1, protowire.BytesType), "invalid_credentials")
	err := status.FromProto(&spb.Status{
		Code:    int32(codes.Unauthenticated),
		Message: "invalid username or password",
		Details: []*anypb.Any{{TypeUrl: "type.googleapis.com/google.rpc.ErrorInfo", Value: info}},
	}).Err()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/login", nil)

	helper.HandleError(context.Background(), runtime.NewServeMux(), &runtime.JSONPb{}, rec, req, err)

	if rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), `"reason":"invalid_credentials"`) {
		t.Errorf("answer = %d %s", rec.Code, rec.Body.String())
	}
}
