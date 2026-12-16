package integration

import (
	"context"
	"slices"
	"strings"
	"sync"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
)

// members is one "username role" line per member of the first page.
func members(t *testing.T, api adminAPI, tenantID string) []string {
	t.Helper()
	res, err := adminv1.NewTenantServiceClient(api.conn).ListTenantMembers(as(t, api.tokens["admin"]),
		&adminv1.ListTenantMembersRequest{TenantId: tenantID})
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, m := range res.GetMembers() {
		lines = append(lines, m.GetUsername()+" "+m.GetRole())
	}
	return lines
}

func TestIntegrationMembers(t *testing.T) {
	api := startAdminAPI(t)
	memberships := adminv1.NewMembershipServiceClient(api.conn)
	admin := as(t, api.tokens["admin"])
	id, other := newTenant(t, api, "One"), newTenant(t, api, "Two")
	add := func(ctx context.Context, tenantID, userID, role string) codes.Code {
		_, err := memberships.AddMember(ctx, &adminv1.AddMemberRequest{TenantId: tenantID, UserId: userID, Role: role})
		return status.Code(err)
	}
	change := func(userID, role string) codes.Code {
		_, err := memberships.ChangeMemberRole(admin, &adminv1.ChangeMemberRoleRequest{TenantId: id, UserId: userID, Role: role})
		return status.Code(err)
	}
	remove := func(ctx context.Context, userID string) codes.Code {
		_, err := memberships.RemoveMember(ctx, &adminv1.RemoveMemberRequest{TenantId: id, UserId: userID})
		return status.Code(err)
	}
	check := func(step string, got, want codes.Code) {
		t.Helper()
		if got != want {
			t.Errorf("%s: %v, want %v", step, got, want)
		}
	}

	for _, caller := range []string{"tenant", "member"} {
		ctx := as(t, api.tokens[caller])
		check(caller+" adds", add(ctx, id, bob, "tenant_admin"), codes.PermissionDenied)
		check(caller+" removes", remove(ctx, alice), codes.PermissionDenied)
		_, err := adminv1.NewTenantServiceClient(api.conn).ListTenantMembers(ctx, &adminv1.ListTenantMembersRequest{TenantId: id})
		check(caller+" lists", status.Code(err), codes.PermissionDenied)
	}
	check("add", add(admin, id, bob, "member"), codes.OK)
	check("add again", add(admin, id, bob, "tenant_admin"), codes.AlreadyExists)
	check("add deactivated", add(admin, id, david, "member"), codes.FailedPrecondition)
	check("add unknown", add(admin, id, unknownID, "member"), codes.NotFound)
	check("add to unknown tenant", add(admin, unknownID, bob, "member"), codes.NotFound)
	if !allows(t, api, bob, id, profileView) || allows(t, api, bob, id, invite) || allows(t, api, bob, other, profileView) {
		t.Errorf("added: want bob a member of this tenant only")
	}
	check("demote the last admin", change(alice, "member"), codes.Aborted)
	check("remove the last admin", remove(admin, alice), codes.Aborted)
	check("promote", change(bob, "tenant_admin"), codes.OK)
	if !allows(t, api, bob, id, invite) {
		t.Errorf("promoted: want bob to invite")
	}
	check("demote", change(bob, "member"), codes.OK)
	if allows(t, api, bob, id, invite) || !allows(t, api, bob, id, profileView) {
		t.Errorf("demoted: want bob a member")
	}
	check("change a non-member", change(carol, "member"), codes.NotFound)
	if got := members(t, api, id); !slices.Equal(got, []string{"alice tenant_admin", "bob member"}) {
		t.Errorf("members = %q", got)
	}
	check("remove", remove(admin, bob), codes.OK)
	check("remove again", remove(admin, bob), codes.NotFound)
	if allows(t, api, bob, id, profileView) || !allows(t, api, alice, other, invite) {
		t.Errorf("removed: want bob denied and the other tenant untouched")
	}

	// a member of a custom role is listed, and can be given a built-in one
	const acme, auditor = "00000002-0000-4000-8000-000000000001", david
	if got := members(t, api, acme); !slices.Contains(got, "david custom") {
		t.Errorf("acme members = %q, want david custom", got)
	}
	res, err := memberships.ChangeMemberRole(admin, &adminv1.ChangeMemberRoleRequest{TenantId: acme, UserId: auditor, Role: "member"})
	if err != nil || res.GetMember().GetRole() != "member" || res.GetMember().GetUserStatus() != "deactivated" {
		t.Errorf("custom to member = %v, %v", res, err)
	}

	// pages by username
	tenants := adminv1.NewTenantServiceClient(api.conn)
	var paged []string
	for token := ""; ; {
		page, err := tenants.ListTenantMembers(admin, &adminv1.ListTenantMembersRequest{TenantId: acme, PageSize: 2, PageToken: token})
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range page.GetMembers() {
			paged = append(paged, m.GetUsername())
		}
		if token = page.GetNextPageToken(); token == "" {
			break
		}
	}
	if !slices.Equal(paged, []string{"alice", "bob", "carol", "david"}) {
		t.Errorf("paged = %q", paged)
	}
}

// Of two changes that would each take a tenant's other admin, one is refused.
func TestIntegrationLastTenantAdminConcurrent(t *testing.T) {
	type pairCase struct {
		first, second string // "demote" or "remove", of alice and of bob
	}
	tests := map[string]pairCase{
		"two demotions":             {first: "demote", second: "demote"},
		"two removals":              {first: "remove", second: "remove"},
		"a demotion with a removal": {first: "demote", second: "remove"},
	}
	api := startAdminAPI(t)
	memberships := adminv1.NewMembershipServiceClient(api.conn)
	admin := as(t, api.tokens["admin"])

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			for round := range 5 {
				id := newTenant(t, api, name)
				if _, err := memberships.AddMember(admin, &adminv1.AddMemberRequest{TenantId: id, UserId: bob, Role: "tenant_admin"}); err != nil {
					t.Fatal(err)
				}
				results := make([]codes.Code, 2)
				var group sync.WaitGroup
				for i, op := range []struct{ kind, userID string }{{tc.first, alice}, {tc.second, bob}} {
					group.Go(func() {
						var err error
						if op.kind == "demote" {
							_, err = memberships.ChangeMemberRole(admin,
								&adminv1.ChangeMemberRoleRequest{TenantId: id, UserId: op.userID, Role: "member"})
						} else {
							_, err = memberships.RemoveMember(admin, &adminv1.RemoveMemberRequest{TenantId: id, UserId: op.userID})
						}
						results[i] = status.Code(err)
					})
				}
				group.Wait()

				slices.Sort(results)
				if !slices.Equal(results, []codes.Code{codes.OK, codes.Aborted}) {
					t.Fatalf("round %d: results = %v", round, results)
				}
				if got := count(t, api, "SELECT count(*) FROM tenant_memberships WHERE tenant_id = $1 AND role = 'tenant_admin'", id); got != 1 {
					t.Fatalf("round %d: admins = %d, want 1", round, got)
				}
				if allows(t, api, alice, id, invite) == allows(t, api, bob, id, invite) {
					t.Fatalf("round %d: OpenFGA does not have exactly one admin", round)
				}
			}
		})
	}
}

func TestIntegrationAddMemberConcurrent(t *testing.T) {
	api := startAdminAPI(t)
	memberships := adminv1.NewMembershipServiceClient(api.conn)
	admin := as(t, api.tokens["admin"])
	id := newTenant(t, api, "One")

	results := make([]codes.Code, 4)
	var group sync.WaitGroup
	for i := range results {
		group.Go(func() {
			_, err := memberships.AddMember(admin, &adminv1.AddMemberRequest{TenantId: id, UserId: bob, Role: "member"})
			results[i] = status.Code(err)
		})
	}
	group.Wait()

	slices.Sort(results)
	if !slices.Equal(results, []codes.Code{codes.OK, codes.AlreadyExists, codes.AlreadyExists, codes.AlreadyExists}) {
		t.Errorf("results = %v", results)
	}
}

// An ID means the same however its letters are written: Postgres reads it as a
// UUID, and OpenFGA compares the text.
func TestIntegrationUpperCaseIDs(t *testing.T) {
	api := startAdminAPI(t)
	tenants := adminv1.NewTenantServiceClient(api.conn)
	memberships := adminv1.NewMembershipServiceClient(api.conn)
	admin := as(t, api.tokens["admin"])
	const dee = "0000000a-0000-4000-8000-00000000000d"
	if _, err := api.db.Exec("INSERT INTO users (id, username, display_name, password_hash) VALUES ($1, 'dee', 'Dee', 'x')", dee); err != nil {
		t.Fatal(err)
	}

	created, err := tenants.CreateTenant(admin, &adminv1.CreateTenantRequest{Name: "Upper", AdminUserId: strings.ToUpper(dee)})
	if err != nil {
		t.Fatal(err)
	}
	id := created.GetTenant().GetId()
	upper := strings.ToUpper(id)
	if !allows(t, api, dee, id, invite) {
		t.Errorf("create: the first admin is denied")
	}
	if _, err := memberships.AddMember(admin, &adminv1.AddMemberRequest{TenantId: upper, UserId: strings.ToUpper(alice), Role: "tenant_admin"}); err != nil {
		t.Fatal(err)
	}
	if !allows(t, api, alice, id, invite) {
		t.Errorf("add: the new admin is denied")
	}
	if _, err := memberships.ChangeMemberRole(admin,
		&adminv1.ChangeMemberRoleRequest{TenantId: upper, UserId: strings.ToUpper(dee), Role: "member"}); err != nil {
		t.Fatal(err)
	}
	if allows(t, api, dee, id, invite) || !allows(t, api, dee, id, profileView) {
		t.Errorf("demote: want a member")
	}
	if _, err := memberships.RemoveMember(admin, &adminv1.RemoveMemberRequest{TenantId: upper, UserId: strings.ToUpper(dee)}); err != nil {
		t.Fatal(err)
	}
	if allows(t, api, dee, id, profileView) {
		t.Errorf("remove: access stays")
	}
}
