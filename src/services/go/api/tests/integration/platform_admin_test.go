package integration

import (
	"context"
	"strings"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/openfga"
	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
)

// platformAllows is what OpenFGA answers for a platform permission of the user.
func platformAllows(t *testing.T, api adminAPI, userID string) bool {
	t.Helper()
	client, err := openfga.NewClient(api.fga)
	if err != nil {
		t.Fatal(err)
	}
	allowed, err := openfga.NewAccessChecker(client).Check(context.Background(), userID,
		model.PermissionPlatformAdminGrant, model.PlatformObject)
	if err != nil {
		t.Fatal(err)
	}
	return allowed
}

func TestIntegrationGrantPlatformAdmin(t *testing.T) {
	api := startAdminAPI(t)
	admins := adminv1.NewPlatformAdminServiceClient(api.conn)
	grant := func(caller, userID string) codes.Code {
		_, err := admins.GrantPlatformAdmin(as(t, api.tokens[caller]), &adminv1.GrantPlatformAdminRequest{UserId: userID})
		return status.Code(err)
	}
	check := func(step string, got, want codes.Code) {
		t.Helper()
		if got != want {
			t.Errorf("%s: %v, want %v", step, got, want)
		}
	}

	for _, caller := range []string{"tenant", "member"} {
		check(caller+" grants", grant(caller, bob), codes.PermissionDenied)
		check(caller+" grants an unknown user", grant(caller, unknownID), codes.PermissionDenied)
	}
	check("unknown", grant("admin", unknownID), codes.NotFound)
	check("deactivated", grant("admin", david), codes.FailedPrecondition)
	if platformAllows(t, api, bob) || platformAllows(t, api, david) {
		t.Errorf("refused: want no access")
	}
	// an upper-case ID names the same user in OpenFGA
	check("grant", grant("admin", strings.ToUpper(bob)), codes.OK)
	check("grant again", grant("admin", bob), codes.OK)
	if !platformAllows(t, api, bob) || platformAllows(t, api, alice) {
		t.Errorf("granted: want bob only")
	}
	if got := count(t, api, "SELECT count(*) FROM platform_admins WHERE user_id = $1", bob); got != 1 {
		t.Errorf("rows = %d, want 1", got)
	}
}
