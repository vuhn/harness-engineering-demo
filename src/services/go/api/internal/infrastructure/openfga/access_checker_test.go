package openfga_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/openfga"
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
				model.PermissionPlatformTenantList, model.PlatformObject)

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

// A store that does not answer fails the check after its own deadline, though the
// caller set none.
func TestAccessCheckerDeadline(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) { <-release }))
	t.Cleanup(server.Close)
	t.Cleanup(func() { close(release) }) // cleanups run last first
	client, err := openfga.NewClient(openfga.Config{APIURL: server.URL, APIToken: "k",
		StoreID: "01ARZ3NDEKTSV4RRFFQ69G5FAV", ModelID: "01ARZ3NDEKTSV4RRFFQ69G5FAW"})
	if err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 1)

	go func() {
		_, err := openfga.NewAccessChecker(client).Check(context.Background(), "u1",
			model.PermissionPlatformTenantList, model.PlatformObject)
		result <- err
	}()

	select {
	case err := <-result:
		if err == nil {
			t.Error("the check answered, want an error")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the check did not give up")
	}
}

func TestBatchCheckRequest(t *testing.T) {
	type batchCase struct {
		userID       string
		status       int
		answer       string
		want         []bool
		wantErr      bool
		wantRequests []string
	}
	const request = "0 user:u1 tenant.folder.view folder:f1, 1 user:u1 tenant.document.view document:d1 HIGHER_CONSISTENCY"
	both := []string{request}
	tests := map[string]batchCase{
		"answered out of order": {userID: "u1", status: http.StatusOK, answer: `{"result":{"1":{"allowed":true},"0":{"allowed":false}}}`,
			want: []bool{false, true}, wantRequests: both},
		"one check failed": {userID: "u1", status: http.StatusOK,
			answer: `{"result":{"0":{"allowed":true},"1":{"error":{"message":"too deep"}}}}`, wantErr: true, wantRequests: both},
		"one answer is missing":  {userID: "u1", status: http.StatusOK, answer: `{"result":{"0":{"allowed":true}}}`, wantErr: true, wantRequests: both},
		"refused by the store":   {userID: "u1", status: http.StatusBadRequest, answer: `{"code":"validation_error"}`, wantErr: true, wantRequests: both},
		"no user is never asked": {status: http.StatusOK, answer: `{"result":{}}`, wantErr: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var requests []string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body struct {
					Checks []struct {
						TupleKey struct{ User, Relation, Object string } `json:"tuple_key"`
						ID       string                                  `json:"correlation_id"`
					} `json:"checks"`
					Consist string `json:"consistency"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
				}
				var checks []string
				for _, c := range body.Checks {
					checks = append(checks, strings.Join([]string{c.ID, c.TupleKey.User, c.TupleKey.Relation, c.TupleKey.Object}, " "))
				}
				requests = append(requests, strings.Join(checks, ", ")+" "+body.Consist)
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

			got, err := openfga.NewAccessChecker(client).BatchCheck(context.Background(), tc.userID, []model.AccessCheck{
				{Permission: model.PermissionTenantFolderView, Object: model.Object{Type: model.ObjectFolder, ID: "f1"}},
				{Permission: model.PermissionTenantDocumentView, Object: model.Object{Type: model.ObjectDocument, ID: "d1"}},
			})

			if !slices.Equal(got, tc.want) || (err != nil) != tc.wantErr || !slices.Equal(requests, tc.wantRequests) {
				t.Errorf("BatchCheck = %v, %v after %q, want %v after %q", got, err, requests, tc.want, tc.wantRequests)
			}
		})
	}
}

// Nothing to check is no request, which OpenFGA would refuse.
func TestBatchCheckOfNothing(t *testing.T) {
	client, err := openfga.NewClient(openfga.Config{APIURL: "http://127.0.0.1:1", APIToken: "k",
		StoreID: "01ARZ3NDEKTSV4RRFFQ69G5FAV", ModelID: "01ARZ3NDEKTSV4RRFFQ69G5FAW"})
	if err != nil {
		t.Fatal(err)
	}
	if got, err := openfga.NewAccessChecker(client).BatchCheck(context.Background(), "u1", nil); err != nil || len(got) != 0 {
		t.Errorf("BatchCheck = %v, %v, want nothing", got, err)
	}
}
