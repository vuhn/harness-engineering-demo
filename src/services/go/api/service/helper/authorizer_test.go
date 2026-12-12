package helper_test

import (
	"context"
	"errors"
	"testing"

	"github.com/vuhn/harness-engineering-demo/api/domain/model"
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
		"unlisted actor is denied":               {allowed: []string{"mock-user"}, actor: "other", wantErr: model.ErrForbidden},
		"empty actor is denied":                  {allowed: []string{"mock-user"}, actor: "", wantErr: model.ErrForbidden},
		"empty actor is denied even when listed": {allowed: []string{""}, actor: "", wantErr: model.ErrForbidden},
		"empty allow list denies everyone":       {allowed: nil, actor: "mock-user", wantErr: model.ErrForbidden},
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
