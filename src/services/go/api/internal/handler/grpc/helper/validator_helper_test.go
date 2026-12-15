package helper_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/helper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/input"
)

func TestStructValidator(t *testing.T) {
	type validateCase struct {
		in      input.PasswordSignIn
		wantErr error
	}

	// the username allows 64 characters
	tests := map[string]validateCase{
		"a full input":              {in: input.PasswordSignIn{Username: "a", Password: "p"}},
		"64 characters (128 bytes)": {in: input.PasswordSignIn{Username: strings.Repeat("é", 64), Password: "p"}},
		"65 characters":             {in: input.PasswordSignIn{Username: strings.Repeat("x", 65), Password: "p"}, wantErr: apperror.ErrInvalidInput},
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
	secret := strings.Repeat("x", 129)

	err := helper.NewStructValidator().Validate(context.Background(), input.PasswordSignIn{Username: "a", Password: secret})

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
