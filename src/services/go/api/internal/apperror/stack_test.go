package apperror_test

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
	"testing"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
)

func TestStackPointsAtWithCause(t *testing.T) {
	_, _, line, _ := runtime.Caller(0)
	err := apperror.ErrUnavailable.WithCause(errors.New("boom")) // the next line
	err = err.WithMessage("kept by a later copy")

	want := fmt.Sprintf("internal/apperror/stack_test.go:%d", line+1)
	if got := err.Origin(); got != want {
		t.Errorf("Origin() = %q, want %q", got, want)
	}
	stack := err.Stack()
	if len(stack) != 1 || !strings.HasSuffix(stack[0], " apperror_test.TestStackPointsAtWithCause") {
		t.Errorf("Stack() = %q, want only this function: frames outside the service are left out", stack)
	}
}

func TestNoStackWithoutACause(t *testing.T) {
	type noStackCase struct {
		err *apperror.AppError
	}

	tests := map[string]noStackCase{
		"a sentinel":   {err: apperror.ErrUnavailable},
		"with message": {err: apperror.ErrNotFound.WithMessage("m")},
		"zero value":   {err: &apperror.AppError{}},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if stack, origin := tc.err.Stack(), tc.err.Origin(); stack != nil || origin != "" {
				t.Errorf("Stack() = %q, Origin() = %q, want none", stack, origin)
			}
		})
	}
}
