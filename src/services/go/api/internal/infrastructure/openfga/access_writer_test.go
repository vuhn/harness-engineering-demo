package openfga

import (
	"testing"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
)

func TestFormat(t *testing.T) {
	type formatCase struct {
		tuple      model.AccessTuple
		wantUser   string
		wantObject string
		wantErr    bool
	}
	acme := model.Object{Type: model.ObjectTenant, ID: "acme"}
	tests := map[string]formatCase{
		"one user":              {tuple: model.AccessTuple{UserID: "u1", Object: acme}, wantUser: "user:u1", wantObject: "tenant:acme"},
		"every user":            {tuple: model.AccessTuple{EveryUser: true, Object: acme}, wantUser: "user:*", wantObject: "tenant:acme"},
		"no user":               {tuple: model.AccessTuple{Object: acme}, wantErr: true},
		"a star as the user id": {tuple: model.AccessTuple{UserID: "*", Object: acme}, wantErr: true},
		"both":                  {tuple: model.AccessTuple{UserID: "u1", EveryUser: true, Object: acme}, wantErr: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			user, object, err := format(tc.tuple)
			if (err != nil) != tc.wantErr || user != tc.wantUser || object != tc.wantObject {
				t.Errorf("format = %q, %q, %v", user, object, err)
			}
		})
	}
}
