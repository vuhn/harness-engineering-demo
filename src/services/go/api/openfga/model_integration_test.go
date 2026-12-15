package openfga_test

import (
	"context"
	"net/http"
	"os"
	"slices"
	"testing"

	"github.com/openfga/go-sdk/client"

	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/openfga"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/openfga/openfgatest"
)

// Who holds which key. Tenant "active" is live with the assistant on, "suspended"
// has no active tuple, "quiet" has the assistant off.
func TestIntegrationModelChecks(t *testing.T) {
	dsl, err := os.ReadFile(modelFile)
	if err != nil {
		t.Fatal(err)
	}
	c, err := openfga.NewClient(openfgatest.NewStore(t, string(dsl)))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	tuple := func(user, relation, object string) client.ClientTupleKey {
		return client.ClientTupleKey{User: user, Relation: relation, Object: object}
	}
	writes := []client.ClientTupleKey{tuple("user:root", "platform_admin", "platform:main")}
	for _, tenant := range []string{"tenant:active", "tenant:suspended", "tenant:quiet"} {
		writes = append(writes, tuple("user:boss", "tenant_admin", tenant), tuple("user:worker", "member", tenant))
	}
	writes = append(writes,
		tuple("user:*", "active", "tenant:active"),
		tuple("user:*", "assistant_on", "tenant:active"),
		tuple("user:*", "assistant_on", "tenant:suspended"),
		tuple("user:*", "active", "tenant:quiet"),
		tuple("user:other", "tenant_admin", "tenant:elsewhere"),
		tuple("user:*", "active", "tenant:elsewhere"),
		tuple("user:*", "assistant_on", "tenant:elsewhere"),
	)
	if _, err := c.Write(ctx).Body(client.ClientWriteRequest{Writes: writes}).Execute(); err != nil {
		t.Fatal(err)
	}

	platformKeys, tenantKeys := listedKeys(t, "platform"), listedKeys(t, "tenant")
	memberKeys := []string{
		"tenant.folder.create", "tenant.member.list", "tenant.profile.view",
		"tenant.tool.rest.use", "tenant.tool.web_search.use",
	}
	toolKeys := []string{"tenant.tool.rest.use", "tenant.tool.web_search.use"}
	without := func(keys, drop []string) []string {
		return slices.DeleteFunc(slices.Clone(keys), func(k string) bool { return slices.Contains(drop, k) })
	}

	type checkCase struct {
		user      string
		object    string
		keys      []string
		wantAllow []string
	}
	tests := map[string]checkCase{
		"platform admin on the platform":     {user: "user:root", object: "platform:main", keys: platformKeys, wantAllow: platformKeys},
		"platform admin in a tenant":         {user: "user:root", object: "tenant:active", keys: tenantKeys},
		"tenant admin in an active tenant":   {user: "user:boss", object: "tenant:active", keys: tenantKeys, wantAllow: tenantKeys},
		"tenant admin on the platform":       {user: "user:boss", object: "platform:main", keys: platformKeys},
		"member in an active tenant":         {user: "user:worker", object: "tenant:active", keys: tenantKeys, wantAllow: memberKeys},
		"member on the platform":             {user: "user:worker", object: "platform:main", keys: platformKeys},
		"admin of another tenant":            {user: "user:other", object: "tenant:active", keys: tenantKeys},
		"outsider":                           {user: "user:nobody", object: "tenant:active", keys: tenantKeys},
		"tenant admin in a suspended tenant": {user: "user:boss", object: "tenant:suspended", keys: tenantKeys},
		"member in a suspended tenant":       {user: "user:worker", object: "tenant:suspended", keys: tenantKeys},
		"tenant admin, assistant off":        {user: "user:boss", object: "tenant:quiet", keys: tenantKeys, wantAllow: without(tenantKeys, toolKeys)},
		"member, assistant off":              {user: "user:worker", object: "tenant:quiet", keys: tenantKeys, wantAllow: without(memberKeys, toolKeys)},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var got []string
			for _, key := range tc.keys {
				res, err := c.Check(ctx).Body(client.ClientCheckRequest{User: tc.user, Relation: key, Object: tc.object}).Execute()
				if err != nil {
					t.Fatalf("check %s: %v", key, err)
				}
				if res.GetAllowed() {
					got = append(got, key)
				}
			}
			if !slices.Equal(got, tc.wantAllow) {
				t.Errorf("allowed = %v, want %v", got, tc.wantAllow)
			}
		})
	}
}

func TestIntegrationRequestWithoutKeyIsRefused(t *testing.T) {
	type keyCase struct {
		header     string
		wantStatus int
	}
	tests := map[string]keyCase{
		"no key":    {wantStatus: http.StatusUnauthorized},
		"wrong key": {header: "Bearer not-the-key", wantStatus: http.StatusUnauthorized},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			req, err := http.NewRequest(http.MethodGet, openfgatest.Server(t).APIURL+"/stores", nil)
			if err != nil {
				t.Fatal(err)
			}
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			_ = res.Body.Close()
			if res.StatusCode != tc.wantStatus {
				t.Errorf("status = %d, want %d", res.StatusCode, tc.wantStatus)
			}
		})
	}
}
