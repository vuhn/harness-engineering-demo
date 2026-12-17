package integration

import (
	"context"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/openfga"
	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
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

func TestIntegrationRevokePlatformAdmin(t *testing.T) {
	api := startAdminAPI(t)
	admins := adminv1.NewPlatformAdminServiceClient(api.conn)
	grant := func(userID string) {
		t.Helper()
		if _, err := admins.GrantPlatformAdmin(as(t, api.tokens["admin"]), &adminv1.GrantPlatformAdminRequest{UserId: userID}); err != nil {
			t.Fatal(err)
		}
	}
	revoke := func(caller, userID string) codes.Code {
		_, err := admins.RevokePlatformAdmin(as(t, api.tokens[caller]), &adminv1.RevokePlatformAdminRequest{UserId: userID})
		return status.Code(err)
	}
	check := func(step string, got, want codes.Code) {
		t.Helper()
		if got != want {
			t.Errorf("%s: %v, want %v", step, got, want)
		}
	}

	for _, caller := range []string{"tenant", "member"} {
		check(caller+" revokes", revoke(caller, admin), codes.PermissionDenied)
		check(caller+" revokes an unknown user", revoke(caller, unknownID), codes.PermissionDenied)
	}
	check("unknown", revoke("admin", unknownID), codes.NotFound)
	check("the last admin", revoke("admin", admin), codes.Aborted)
	check("not an admin", revoke("admin", bob), codes.OK)
	if !platformAllows(t, api, admin) {
		t.Errorf("refused: the admin keeps access")
	}

	grant(bob)
	check("bob acts as admin", revoke("member", unknownID), codes.NotFound)
	check("revoke", revoke("admin", strings.ToUpper(bob)), codes.OK)
	check("denied on the next request", revoke("member", unknownID), codes.PermissionDenied)
	if platformAllows(t, api, bob) {
		t.Errorf("revoked: want no access")
	}

	// a deactivated admin does not count, and can be revoked
	grant(bob)
	if _, err := api.db.Exec("UPDATE users SET status = 'deactivated' WHERE id = $1", bob); err != nil {
		t.Fatal(err)
	}
	check("the last active admin", revoke("admin", admin), codes.Aborted)
	check("a deactivated admin", revoke("admin", bob), codes.OK)
}

// queued runs the calls while the test holds the lock of the platform admins,
// starting each once the ones before it wait for it, and then lets go. All of
// them have passed the first permission check, and take the lock in the order
// given, which is the order of the answers.
func queued(t *testing.T, api adminAPI, calls ...func() codes.Code) []codes.Code {
	t.Helper()
	holder, err := api.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	// the key of postgres.platformAdminsLockKey
	if _, err := holder.Exec("SELECT pg_advisory_xact_lock(7010002)"); err != nil {
		t.Fatal(err)
	}
	results := make([]codes.Code, len(calls))
	var group sync.WaitGroup
	// let go before waiting, also when the test stops here
	defer group.Wait()
	defer func() { _ = holder.Rollback() }()
	const waiting = "SELECT count(*) FROM pg_locks WHERE locktype = 'advisory' AND objid = 7010002 AND NOT granted " +
		"AND database = (SELECT oid FROM pg_database WHERE datname = current_database())"
	for i, call := range calls {
		group.Go(func() { results[i] = call() })
		for deadline := time.Now().Add(5 * time.Second); count(t, api, waiting) != i+1; time.Sleep(10 * time.Millisecond) {
			if time.Now().After(deadline) {
				t.Fatalf("call %d did not wait for the lock of the platform admins", i)
			}
		}
	}
	if err := holder.Rollback(); err != nil {
		t.Fatal(err)
	}
	group.Wait()
	return results
}

// Of two admins who each take the other away at once, the second is refused: by
// then it is no longer an admin, or no longer active.
func TestIntegrationLastPlatformAdminConcurrent(t *testing.T) {
	type pairCase struct {
		first, second string // "revoke" or "deactivate": of admin by bob, and of bob by admin
		want          codes.Code
	}
	tests := map[string]pairCase{
		"two revokes":                {first: "revoke", second: "revoke", want: codes.PermissionDenied},
		"two deactivations":          {first: "deactivate", second: "deactivate", want: codes.Unauthenticated},
		"a revoke with deactivation": {first: "revoke", second: "deactivate", want: codes.PermissionDenied},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			api := startAdminAPI(t)
			admins := adminv1.NewPlatformAdminServiceClient(api.conn)
			if _, err := admins.GrantPlatformAdmin(as(t, api.tokens["admin"]), &adminv1.GrantPlatformAdminRequest{UserId: bob}); err != nil {
				t.Fatal(err)
			}
			change := func(kind, caller, userID string) func() codes.Code {
				ctx := as(t, api.tokens[caller])
				return func() codes.Code {
					if kind == "deactivate" {
						_, err := adminv1.NewUserServiceClient(api.conn).DeactivateUser(ctx, &adminv1.DeactivateUserRequest{UserId: userID})
						return status.Code(err)
					}
					_, err := admins.RevokePlatformAdmin(ctx, &adminv1.RevokePlatformAdminRequest{UserId: userID})
					return status.Code(err)
				}
			}

			got := queued(t, api, change(tc.first, "member", admin), change(tc.second, "admin", bob))

			if !slices.Equal(got, []codes.Code{codes.OK, tc.want}) {
				t.Errorf("results = %v, want %v then %v", got, codes.OK, tc.want)
			}
			if left := count(t, api, "SELECT count(*) FROM platform_admins pa JOIN users u ON u.id = pa.user_id WHERE u.status = 'active'"); left != 1 {
				t.Errorf("active admins = %d, want 1", left)
			}
			// a deactivation keeps the tuple, a revoke removes it
			tuples, rows := 0, count(t, api, "SELECT count(*) FROM platform_admins")
			for _, userID := range []string{admin, bob} {
				if platformAllows(t, api, userID) {
					tuples++
				}
			}
			if tuples != rows {
				t.Errorf("tuples = %d, rows = %d, want the same", tuples, rows)
			}
		})
	}
}

func TestIntegrationDeactivateUser(t *testing.T) {
	api := startAdminAPI(t)
	users := adminv1.NewUserServiceClient(api.conn)
	auth := apiv1.NewAuthServiceClient(api.conn)
	deactivate := func(caller, userID string) codes.Code {
		_, err := users.DeactivateUser(as(t, api.tokens[caller]), &adminv1.DeactivateUserRequest{UserId: userID})
		return status.Code(err)
	}
	check := func(step string, got, want codes.Code) {
		t.Helper()
		if got != want {
			t.Errorf("%s: %v, want %v", step, got, want)
		}
	}
	// a tenant with alice as its only admin, stored in both places
	id := newTenant(t, api, "One")

	for _, caller := range []string{"tenant", "member"} {
		check(caller+" deactivates", deactivate(caller, bob), codes.PermissionDenied)
		check(caller+" deactivates an unknown user", deactivate(caller, unknownID), codes.PermissionDenied)
	}
	check("unknown", deactivate("admin", unknownID), codes.NotFound)
	check("the last admin", deactivate("admin", admin), codes.Aborted)
	check("before", deactivate("member", unknownID), codes.PermissionDenied)

	// alice is acme's only active tenant admin, which does not protect her
	check("deactivate", deactivate("admin", strings.ToUpper(alice)), codes.OK)
	check("again", deactivate("admin", alice), codes.OK)
	check("the live token", deactivate("tenant", bob), codes.Unauthenticated)
	_, err := auth.SignIn(as(t, ""), &apiv1.SignInRequest{Username: "alice", Password: "demo-password"})
	check("sign in", status.Code(err), codes.Unauthenticated)
	if !allows(t, api, alice, id, invite) {
		t.Errorf("want the tuples kept: the status is what denies")
	}

	reactivate := func(caller, userID string) codes.Code {
		_, err := users.ReactivateUser(as(t, api.tokens[caller]), &adminv1.ReactivateUserRequest{UserId: userID})
		return status.Code(err)
	}
	check("a member reactivates", reactivate("member", alice), codes.PermissionDenied)
	check("a member reactivates an unknown user", reactivate("member", unknownID), codes.PermissionDenied)
	check("a deactivated user reactivates themselves", reactivate("tenant", alice), codes.Unauthenticated)
	check("reactivate unknown", reactivate("admin", unknownID), codes.NotFound)
	check("reactivate", reactivate("admin", strings.ToUpper(alice)), codes.OK)
	check("reactivate again", reactivate("admin", alice), codes.OK)
	check("the same token", deactivate("tenant", bob), codes.PermissionDenied)
	_, err = auth.SignIn(as(t, ""), &apiv1.SignInRequest{Username: "alice", Password: "demo-password"})
	check("sign in again", status.Code(err), codes.OK)

	// an admin who was deactivated, not revoked, is an admin again
	if _, err := adminv1.NewPlatformAdminServiceClient(api.conn).GrantPlatformAdmin(as(t, api.tokens["admin"]),
		&adminv1.GrantPlatformAdminRequest{UserId: bob}); err != nil {
		t.Fatal(err)
	}
	check("deactivate an admin", deactivate("admin", bob), codes.OK)
	check("while deactivated", deactivate("member", unknownID), codes.Unauthenticated)
	check("reactivate an admin", reactivate("admin", bob), codes.OK)
	check("acts as admin again", deactivate("member", unknownID), codes.NotFound)
}

// Two admins who each give up their own place at once both pass the second
// check, so only the last-admin rule can refuse the second.
func TestIntegrationLastPlatformAdminSelfConcurrent(t *testing.T) {
	type selfCase struct {
		first, second string // "revoke" or "deactivate", of oneself
	}
	tests := map[string]selfCase{
		"two revokes":                {first: "revoke", second: "revoke"},
		"two deactivations":          {first: "deactivate", second: "deactivate"},
		"a revoke with deactivation": {first: "revoke", second: "deactivate"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			api := startAdminAPI(t)
			admins := adminv1.NewPlatformAdminServiceClient(api.conn)
			users := adminv1.NewUserServiceClient(api.conn)
			if _, err := admins.GrantPlatformAdmin(as(t, api.tokens["admin"]), &adminv1.GrantPlatformAdminRequest{UserId: bob}); err != nil {
				t.Fatal(err)
			}
			onSelf := func(kind, caller, userID string) func() codes.Code {
				ctx := as(t, api.tokens[caller])
				return func() codes.Code {
					if kind == "deactivate" {
						_, err := users.DeactivateUser(ctx, &adminv1.DeactivateUserRequest{UserId: userID})
						return status.Code(err)
					}
					_, err := admins.RevokePlatformAdmin(ctx, &adminv1.RevokePlatformAdminRequest{UserId: userID})
					return status.Code(err)
				}
			}

			got := queued(t, api, onSelf(tc.first, "admin", admin), onSelf(tc.second, "member", bob))

			if !slices.Equal(got, []codes.Code{codes.OK, codes.Aborted}) {
				t.Errorf("results = %v, want OK then Aborted", got)
			}
			if left := count(t, api, "SELECT count(*) FROM platform_admins pa JOIN users u ON u.id = pa.user_id WHERE u.status = 'active'"); left != 1 {
				t.Errorf("active admins = %d, want 1", left)
			}
		})
	}
}

// A caller who is being revoked or deactivated cannot undo it with a request
// that passed the first check while they could still act.
func TestIntegrationLostRightWhileWaiting(t *testing.T) {
	type raceCase struct {
		take, undo string
		want       codes.Code
	}
	tests := map[string]raceCase{
		"revoked, then grants themselves":          {take: "revoke", undo: "grant", want: codes.PermissionDenied},
		"deactivated, then reactivates themselves": {take: "deactivate", undo: "reactivate", want: codes.Unauthenticated},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			api := startAdminAPI(t)
			admins := adminv1.NewPlatformAdminServiceClient(api.conn)
			users := adminv1.NewUserServiceClient(api.conn)
			asAdmin, asBob := as(t, api.tokens["admin"]), as(t, api.tokens["member"])
			if _, err := admins.GrantPlatformAdmin(asAdmin, &adminv1.GrantPlatformAdminRequest{UserId: bob}); err != nil {
				t.Fatal(err)
			}
			calls := map[string]func() codes.Code{
				"revoke": func() codes.Code {
					_, err := admins.RevokePlatformAdmin(asAdmin, &adminv1.RevokePlatformAdminRequest{UserId: bob})
					return status.Code(err)
				},
				"grant": func() codes.Code {
					_, err := admins.GrantPlatformAdmin(asBob, &adminv1.GrantPlatformAdminRequest{UserId: bob})
					return status.Code(err)
				},
				"deactivate": func() codes.Code {
					_, err := users.DeactivateUser(asAdmin, &adminv1.DeactivateUserRequest{UserId: bob})
					return status.Code(err)
				},
				"reactivate": func() codes.Code {
					_, err := users.ReactivateUser(asBob, &adminv1.ReactivateUserRequest{UserId: bob})
					return status.Code(err)
				},
			}

			got := queued(t, api, calls[tc.take], calls[tc.undo])

			if !slices.Equal(got, []codes.Code{codes.OK, tc.want}) {
				t.Errorf("results = %v, want %v then %v", got, codes.OK, tc.want)
			}
			if n := count(t, api, "SELECT count(*) FROM platform_admins pa JOIN users u ON u.id = pa.user_id "+
				"WHERE pa.user_id = $1 AND u.status = 'active'", bob); n != 0 {
				t.Errorf("bob is an active admin still")
			}
		})
	}
}

// The row and the tuple agree after grants and revokes of one user at once.
func TestIntegrationGrantRevokeConcurrent(t *testing.T) {
	api := startAdminAPI(t)
	admins := adminv1.NewPlatformAdminServiceClient(api.conn)
	admin := as(t, api.tokens["admin"])

	for round := range 5 {
		results := make([]codes.Code, 4)
		var group sync.WaitGroup
		for i := range results {
			group.Go(func() {
				var err error
				if i%2 == 0 {
					_, err = admins.GrantPlatformAdmin(admin, &adminv1.GrantPlatformAdminRequest{UserId: bob})
				} else {
					_, err = admins.RevokePlatformAdmin(admin, &adminv1.RevokePlatformAdminRequest{UserId: bob})
				}
				results[i] = status.Code(err)
			})
		}
		group.Wait()

		if !slices.Equal(results, []codes.Code{codes.OK, codes.OK, codes.OK, codes.OK}) {
			t.Fatalf("round %d: results = %v", round, results)
		}
		rows := count(t, api, "SELECT count(*) FROM platform_admins WHERE user_id = $1", bob)
		if platformAllows(t, api, bob) != (rows == 1) {
			t.Fatalf("round %d: rows = %d, and OpenFGA disagrees", round, rows)
		}
	}
}

// A write that OpenFGA refuses, after the check passed, changes no row.
func TestIntegrationPlatformAdminWriteFailureRollsBack(t *testing.T) {
	type failCase struct {
		grantFirst bool
		revoke     bool
		wantRows   int
	}
	tests := map[string]failCase{
		"grant":  {wantRows: 0},
		"revoke": {grantFirst: true, revoke: true, wantRows: 1},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			api := startAdminAPI(t)
			if tc.grantFirst {
				_, err := adminv1.NewPlatformAdminServiceClient(api.conn).GrantPlatformAdmin(as(t, api.tokens["admin"]),
					&adminv1.GrantPlatformAdminRequest{UserId: bob})
				if err != nil {
					t.Fatal(err)
				}
			}
			conn, writes := startRefusingWrites(t, api)
			admins := adminv1.NewPlatformAdminServiceClient(conn)

			var err error
			if tc.revoke {
				_, err = admins.RevokePlatformAdmin(as(t, api.tokens["admin"]), &adminv1.RevokePlatformAdminRequest{UserId: bob})
			} else {
				_, err = admins.GrantPlatformAdmin(as(t, api.tokens["admin"]), &adminv1.GrantPlatformAdminRequest{UserId: bob})
			}

			if status.Code(err) != codes.Unavailable || writes.Load() == 0 {
				t.Errorf("code = %v (%v), writes tried = %d, want Unavailable after a write", status.Code(err), err, writes.Load())
			}
			if got := count(t, api, "SELECT count(*) FROM platform_admins WHERE user_id = $1", bob); got != tc.wantRows {
				t.Errorf("rows = %d, want %d", got, tc.wantRows)
			}
		})
	}
}
