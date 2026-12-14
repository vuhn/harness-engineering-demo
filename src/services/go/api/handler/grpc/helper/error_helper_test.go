package helper_test

import (
	"errors"
	"fmt"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/vuhn/harness-engineering-demo/api/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/handler/grpc/helper"
)

func TestToStatus(t *testing.T) {
	type statusCase struct {
		err      error
		wantCode codes.Code
		// wantMsg is the exact status message; for an unknown error it is generic, so the
		// original text can never leak.
		wantMsg string
	}

	tests := map[string]statusCase{
		"nil":                {err: nil, wantCode: codes.OK, wantMsg: ""},
		"invalid input":      {err: fmt.Errorf("x: %w", model.ErrInvalidInput), wantCode: codes.InvalidArgument, wantMsg: "x: invalid input"},
		"forbidden":          {err: model.ErrForbidden, wantCode: codes.PermissionDenied, wantMsg: "permission denied"},
		"unauthenticated":    {err: fmt.Errorf("token x: %w", model.ErrUnauthenticated), wantCode: codes.Unauthenticated, wantMsg: "unauthenticated"},
		"too many attempts":  {err: fmt.Errorf("x: %w", model.ErrTooManyAttempts), wantCode: codes.ResourceExhausted, wantMsg: "too many attempts"},
		"store unavailable":  {err: fmt.Errorf("dial 10.0.0.1: %w", model.ErrUnavailable), wantCode: codes.Unavailable, wantMsg: "unavailable"},
		"unknown is generic": {err: errors.New("db password leaked"), wantCode: codes.Internal, wantMsg: "internal error"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			err := helper.ToStatus(tc.err)

			if got := status.Code(err); got != tc.wantCode {
				t.Errorf("code = %v, want %v", got, tc.wantCode)
			}
			if got := status.Convert(err).Message(); got != tc.wantMsg {
				t.Errorf("message = %q, want %q", got, tc.wantMsg)
			}
		})
	}
}
