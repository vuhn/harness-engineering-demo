package helper_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/vuhn/harness-engineering-demo/api/handler/grpc/helper"
	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/usecase/input"
)

func TestStructValidator(t *testing.T) {
	type validateCase struct {
		in      input.SayHello
		wantErr error
	}

	tests := map[string]validateCase{
		"empty name":                 {in: input.SayHello{Actor: "a"}},
		"100 characters (200 bytes)": {in: input.SayHello{Actor: "a", Name: strings.Repeat("é", 100)}},
		"101 characters":             {in: input.SayHello{Actor: "a", Name: strings.Repeat("x", 101)}, wantErr: apperror.ErrInvalidInput},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			err := helper.NewStructValidator().Validate(context.Background(), tc.in)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

// The error names the field and the rule, never the submitted value.
func TestStructValidator_ErrorDoesNotEchoValue(t *testing.T) {
	secret := strings.Repeat("x", 101)

	err := helper.NewStructValidator().Validate(context.Background(), input.SayHello{Actor: "a", Name: secret})

	if err == nil || strings.Contains(err.Error(), secret) {
		t.Fatalf("err = %v, want an error without the submitted value", err)
	}
}

// A value the validator cannot check is an error, not a silent pass, and not an input error.
func TestStructValidator_NonStructIsNotInvalidInput(t *testing.T) {
	err := helper.NewStructValidator().Validate(context.Background(), 42)

	if err == nil || errors.Is(err, apperror.ErrInvalidInput) {
		t.Fatalf("err = %v, want a non-ErrInvalidInput error", err)
	}
}
