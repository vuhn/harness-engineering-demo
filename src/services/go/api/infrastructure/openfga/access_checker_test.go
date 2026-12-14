package openfga_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/vuhn/harness-engineering-demo/api/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/infrastructure/openfga"
)

func TestAccessCheckerRequest(t *testing.T) {
	type checkCase struct {
		userID      string
		status      int
		answer      string
		wantAllowed bool
		wantErr     bool
		wantCalls   int
		wantRequest string
	}
	const request = "user:u1 platform.tenant.list platform:main 01ARZ3NDEKTSV4RRFFQ69G5FAW HIGHER_CONSISTENCY"
	tests := map[string]checkCase{
		"allowed":                   {userID: "u1", status: http.StatusOK, answer: `{"allowed":true}`, wantAllowed: true, wantCalls: 1, wantRequest: request},
		"denied":                    {userID: "u1", status: http.StatusOK, answer: `{"allowed":false}`, wantCalls: 1, wantRequest: request},
		"refused by store":          {userID: "u1", status: http.StatusBadRequest, answer: `{"code":"validation_error"}`, wantErr: true, wantCalls: 1, wantRequest: request},
		"no user is never asked":    {status: http.StatusOK, answer: `{"allowed":true}`, wantErr: true},
		"every user is never asked": {userID: "*", status: http.StatusOK, answer: `{"allowed":true}`, wantErr: true},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			calls := 0
			var body struct {
				TupleKey struct{ User, Relation, Object string } `json:"tuple_key"`
				Model    string                                  `json:"authorization_model_id"`
				Consist  string                                  `json:"consistency"`
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.answer))
			}))
			t.Cleanup(server.Close)
			client, err := openfga.NewClient(openfga.Config{APIURL: server.URL, APIToken: "k",
				StoreID: "01ARZ3NDEKTSV4RRFFQ69G5FAV", ModelID: "01ARZ3NDEKTSV4RRFFQ69G5FAW"})
			if err != nil {
				t.Fatal(err)
			}

			allowed, err := openfga.NewAccessChecker(client).Check(context.Background(), tc.userID,
				model.PermissionPlatformTenantList, model.Object{Type: model.ObjectPlatform, ID: model.PlatformID})

			if allowed != tc.wantAllowed || (err != nil) != tc.wantErr || calls != tc.wantCalls {
				t.Fatalf("Check = %v, %v after %d calls", allowed, err, calls)
			}
			// empty when the store was never asked
			got := strings.TrimSpace(strings.Join([]string{body.TupleKey.User, body.TupleKey.Relation, body.TupleKey.Object, body.Model, body.Consist}, " "))
			if got != tc.wantRequest {
				t.Errorf("request = %q, want %q", got, tc.wantRequest)
			}
		})
	}
}
