package openfga_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/openfga/go-sdk/client"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/openfga"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/openfga/openfgatest"
)

func TestIntegrationTwoStoresOfOneName(t *testing.T) {
	ctx := context.Background()
	cfg := openfgatest.Server(t)
	name := fmt.Sprintf("kh-test-%d", time.Now().UnixNano())
	c, err := openfga.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		created, err := c.CreateStore(ctx).Body(client.ClientCreateStoreRequest{Name: name}).Execute()
		if err != nil {
			t.Fatal(err)
		}
		store := cfg
		store.StoreID = created.GetId()
		openfgatest.DeleteStoreAfter(t, store)
	}
	if id, err := openfga.EnsureStore(ctx, cfg, name); err == nil {
		t.Errorf("EnsureStore picked %s of two stores", id)
	}
}

// A change too large for one Write stops part way when a later Write is refused.
// The deletes must already be applied by then.
func TestIntegrationSplitChangeSendsDeletesFirst(t *testing.T) {
	dsl, err := os.ReadFile("../../../openfga/model.fga")
	if err != nil {
		t.Fatal(err)
	}
	c, err := openfga.NewClient(openfgatest.NewStore(t, string(dsl)))
	if err != nil {
		t.Fatal(err)
	}
	writer := openfga.NewAccessWriter(c)
	ctx := context.Background()

	acme := model.Object{Type: model.ObjectTenant, ID: "acme"}
	old := model.AccessTuple{UserID: "old", Relation: model.RelationTenantAdmin, Object: acme}
	if err := writer.Apply(ctx, model.AccessChange{Writes: []model.AccessTuple{old}}); err != nil {
		t.Fatal(err)
	}
	change := model.AccessChange{Deletes: []model.AccessTuple{old}}
	for i := range 100 {
		change.Writes = append(change.Writes, model.AccessTuple{UserID: fmt.Sprintf("u%d", i), Relation: model.RelationMember, Object: acme})
	}
	change.Writes = append(change.Writes, model.AccessTuple{UserID: "last", Relation: "not_in_the_model", Object: acme})

	if err := writer.Apply(ctx, change); err == nil {
		t.Fatalf("error = %v, want the second Write refused", err)
	}
	res, err := c.Check(ctx).Body(client.ClientCheckRequest{User: "user:old", Relation: string(model.RelationTenantAdmin), Object: "tenant:acme"}).Execute()
	if err != nil {
		t.Fatal(err)
	}
	if res.GetAllowed() {
		t.Error("the removed tuple is still there")
	}
}

func TestIntegrationAccessWriter(t *testing.T) {
	dsl, err := os.ReadFile("../../../openfga/model.fga")
	if err != nil {
		t.Fatal(err)
	}
	c, err := openfga.NewClient(openfgatest.NewStore(t, string(dsl)))
	if err != nil {
		t.Fatal(err)
	}
	writer := openfga.NewAccessWriter(c)
	ctx := context.Background()

	members := func(from, to int) []model.AccessTuple {
		var tuples []model.AccessTuple
		for i := from; i < to; i++ {
			tuples = append(tuples, model.AccessTuple{
				UserID: fmt.Sprintf("u%d", i), Relation: model.RelationMember,
				Object: model.Object{Type: model.ObjectTenant, ID: "acme"},
			})
		}
		return tuples
	}
	// the steps run in order on one store
	type applyCase struct {
		name      string
		change    model.AccessChange
		wantCount int
	}
	steps := []applyCase{
		{name: "more than one Write holds", change: model.AccessChange{Writes: members(0, 250)}, wantCount: 250},
		{name: "tuples already there", change: model.AccessChange{Writes: members(0, 251)}, wantCount: 251},
		{name: "tuples already gone", change: model.AccessChange{Deletes: members(245, 300)}, wantCount: 245},
		{name: "both at once", change: model.AccessChange{Writes: members(300, 401), Deletes: members(0, 120)}, wantCount: 226},
		{name: "nothing", wantCount: 226},
	}
	for _, step := range steps {
		t.Run(step.name, func(t *testing.T) {
			if err := writer.Apply(ctx, step.change); err != nil {
				t.Fatal(err)
			}
			got, token := 0, ""
			for {
				size := int32(100)
				page, err := c.Read(ctx).Body(client.ClientReadRequest{}).Options(client.ClientReadOptions{PageSize: &size, ContinuationToken: &token}).Execute()
				if err != nil {
					t.Fatal(err)
				}
				got += len(page.GetTuples())
				if token = page.GetContinuationToken(); token == "" {
					break
				}
			}
			if got != step.wantCount {
				t.Errorf("tuples = %d, want %d", got, step.wantCount)
			}
		})
	}
}

// The permission follows its tuple, at once.
func TestIntegrationAccessChecker(t *testing.T) {
	dsl, err := os.ReadFile("../../../openfga/model.fga")
	if err != nil {
		t.Fatal(err)
	}
	c, err := openfga.NewClient(openfgatest.NewStore(t, string(dsl)))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	writer, checker := openfga.NewAccessWriter(c), openfga.NewAccessChecker(c)
	admin := model.AccessTuple{UserID: "admin", Relation: model.RelationPlatformAdmin, Object: model.PlatformObject}
	check := func(user string, want bool) {
		t.Helper()
		for _, key := range []model.Permission{model.PermissionPlatformTenantList, model.PermissionPlatformTenantView} {
			got, err := checker.Check(ctx, user, key, model.PlatformObject)
			if err != nil || got != want {
				t.Errorf("Check(%s, %s) = %v, %v, want %v", user, key, got, err, want)
			}
		}
	}

	if err := writer.Apply(ctx, model.AccessChange{Writes: []model.AccessTuple{admin}}); err != nil {
		t.Fatal(err)
	}
	check("admin", true)
	check("alice", false)
	if err := writer.Apply(ctx, model.AccessChange{Deletes: []model.AccessTuple{admin}}); err != nil {
		t.Fatal(err)
	}
	check("admin", false)
}

// More checks than one call holds, answered in their order.
func TestIntegrationBatchCheck(t *testing.T) {
	dsl, err := os.ReadFile("../../../openfga/model.fga")
	if err != nil {
		t.Fatal(err)
	}
	c, err := openfga.NewClient(openfgatest.NewStore(t, string(dsl)))
	if err != nil {
		t.Fatal(err)
	}
	acme := model.Object{Type: model.ObjectTenant, ID: "acme"}
	change := model.AccessChange{Writes: []model.AccessTuple{
		{EveryUser: true, Relation: model.RelationActive, Object: acme},
		{UserID: "ann", Relation: model.RelationMember, Object: acme},
	}}
	var checks []model.AccessCheck
	for i := range 120 {
		folder := model.Object{Type: model.ObjectFolder, ID: fmt.Sprintf("f%d", i)}
		change.Writes = append(change.Writes, model.AccessTuple{Subject: acme, Relation: model.RelationTenant, Object: folder})
		if i%3 == 0 {
			change.Writes = append(change.Writes, model.AccessTuple{UserID: "ann", Relation: model.RelationOwner, Object: folder})
		}
		checks = append(checks, model.AccessCheck{Permission: model.PermissionTenantFolderView, Object: folder})
	}
	if err := openfga.NewAccessWriter(c).Apply(context.Background(), change); err != nil {
		t.Fatal(err)
	}

	got, err := openfga.NewAccessChecker(c).BatchCheck(context.Background(), "ann", checks)

	if err != nil || len(got) != len(checks) {
		t.Fatalf("BatchCheck = %d answers, %v", len(got), err)
	}
	for i, allowed := range got {
		if allowed != (i%3 == 0) {
			t.Errorf("folder %d: allowed = %v", i, allowed)
		}
	}
}
