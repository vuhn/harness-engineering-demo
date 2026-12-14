package helper_test

import (
	"context"
	"errors"
	"testing"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/service/helper"
)

func TestAllowListAuthorizer(t *testing.T) {
	type authorizeCase struct {
		allowed []string
		actor   string
		wantErr error
	}

	tests := map[string]authorizeCase{
		"listed actor is allowed":                {allowed: []string{"mock-user"}, actor: "mock-user"},
		"unlisted actor is denied":               {allowed: []string{"mock-user"}, actor: "other", wantErr: apperror.ErrPermissionDenied},
		"empty actor is denied":                  {allowed: []string{"mock-user"}, actor: "", wantErr: apperror.ErrPermissionDenied},
		"empty actor is denied even when listed": {allowed: []string{""}, actor: "", wantErr: apperror.ErrPermissionDenied},
		"empty allow list denies everyone":       {allowed: nil, actor: "mock-user", wantErr: apperror.ErrPermissionDenied},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			err := helper.NewAllowListAuthorizer(tc.allowed...).Authorize(context.Background(), tc.actor, "x")

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
		})
	}
}
