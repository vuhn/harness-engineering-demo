package apperror_test

import (
	"errors"
	"fmt"
	"testing"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
)

func TestGRPCStatus(t *testing.T) {
	type statusCase struct {
		err        *apperror.AppError
		wantCode   codes.Code
		wantMsg    string
		wantReason string
	}

	cause := errors.New("dial 10.0.0.1: password=secret")
	of := func(kind apperror.Kind) *apperror.AppError { return apperror.New(kind, "c").WithCause(cause) }
	tests := map[string]statusCase{
		"internal":            {err: of(apperror.KindInternal), wantCode: codes.Internal, wantReason: "c"},
		"zero value":          {err: &apperror.AppError{}, wantCode: codes.Internal},
		"unknown kind":        {err: of(apperror.Kind(99)), wantCode: codes.Internal, wantReason: "c"},
		"invalid input":       {err: of(apperror.KindInvalidInput), wantCode: codes.InvalidArgument, wantReason: "c"},
		"failed precondition": {err: of(apperror.KindFailedPrecondition), wantCode: codes.FailedPrecondition, wantReason: "c"},
		"unauthenticated":     {err: of(apperror.KindUnauthenticated), wantCode: codes.Unauthenticated, wantReason: "c"},
		"permission denied":   {err: of(apperror.KindPermissionDenied), wantCode: codes.PermissionDenied, wantReason: "c"},
		"not found":           {err: of(apperror.KindNotFound), wantCode: codes.NotFound, wantReason: "c"},
		"already exists":      {err: of(apperror.KindAlreadyExists), wantCode: codes.AlreadyExists, wantReason: "c"},
		"conflict":            {err: of(apperror.KindConflict), wantCode: codes.Aborted, wantReason: "c"},
		"too many attempts":   {err: of(apperror.KindTooManyAttempts), wantCode: codes.ResourceExhausted, wantReason: "c"},
		"unavailable":         {err: of(apperror.KindUnavailable), wantCode: codes.Unavailable, wantReason: "c"},
		"with a message": {
			err:      of(apperror.KindNotFound).WithMessage("no such user"),
			wantCode: codes.NotFound, wantMsg: "no such user", wantReason: "c",
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			st := tc.err.GRPCStatus()

			var reason string
			for _, d := range st.Details() {
				if info, ok := d.(*errdetails.ErrorInfo); ok {
					reason = info.GetReason()
				}
			}
			if st.Code() != tc.wantCode || st.Message() != tc.wantMsg || reason != tc.wantReason {
				t.Errorf("got %v %q %q, want %v %q %q",
					st.Code(), st.Message(), reason, tc.wantCode, tc.wantMsg, tc.wantReason)
			}
		})
	}
}

func TestError(t *testing.T) {
	type errorCase struct {
		err  *apperror.AppError
		want string
	}

	base := apperror.New(apperror.KindNotFound, "user_not_found")
	tests := map[string]errorCase{
		"code only":         {err: base, want: "user_not_found"},
		"message":           {err: base.WithMessage("no such user"), want: "user_not_found: no such user"},
		"cause":             {err: base.WithCause(errors.New("boom")), want: "user_not_found: boom"},
		"message and cause": {err: base.WithMessage("m").WithCause(errors.New("boom")), want: "user_not_found: m: boom"},
		"copies leave base": {err: base, want: "user_not_found"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := tc.err.Error(); got != tc.want {
				t.Errorf("Error() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestIs(t *testing.T) {
	type isCase struct {
		err    error
		target error
		want   bool
	}

	cause := errors.New("boom")
	tests := map[string]isCase{
		"wrapped copy":   {err: fmt.Errorf("x: %w", apperror.ErrNotFound.WithCause(cause)), target: apperror.ErrNotFound, want: true},
		"its cause":      {err: apperror.ErrUnavailable.WithCause(cause), target: cause, want: true},
		"another error":  {err: apperror.ErrNotFound, target: apperror.ErrUnavailable, want: false},
		"same kind only": {err: apperror.New(apperror.KindNotFound, "user_not_found"), target: apperror.ErrNotFound, want: false},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := errors.Is(tc.err, tc.target); got != tc.want {
				t.Errorf("errors.Is = %v, want %v", got, tc.want)
			}
		})
	}
}
