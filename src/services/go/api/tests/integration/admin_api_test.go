package integration

import (
	"context"
	"database/sql"
	"os"
	"testing"

	"google.golang.org/grpc"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/openfga"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/openfga/openfgatest"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

// adminAPI is the api command over a seeded Postgres and a new OpenFGA store in
// which only admin is a platform admin.
type adminAPI struct {
	db     *sql.DB
	conn   *grpc.ClientConn
	url    string
	fga    openfga.Config
	tokens map[string]string // by caller: "admin", "tenant" (alice, a tenant_admin) and "member" (bob)
}

func startAdminAPI(t *testing.T, datasets ...string) adminAPI {
	t.Helper()
	dsl, err := os.ReadFile(moduleDir + "/openfga/model.fga")
	if err != nil {
		t.Fatal(err)
	}
	fga := openfgatest.NewStore(t, string(dsl))
	url := newDatabase(t, datasets...)
	db, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	client, err := openfga.NewClient(fga)
	if err != nil {
		t.Fatal(err)
	}
	if err := openfga.NewAccessWriter(client).Apply(context.Background(), model.AccessChange{Writes: []model.AccessTuple{{
		UserID: admin, Relation: model.RelationPlatformAdmin, Object: model.PlatformObject,
	}}}); err != nil {
		t.Fatal(err)
	}
	api := adminAPI{db: db, url: url, fga: fga, conn: startAPI(t, url, fga)}
	auth := apiv1.NewAuthServiceClient(api.conn)
	api.tokens = map[string]string{}
	for caller, username := range map[string]string{"admin": "admin", "tenant": "alice", "member": "bob"} {
		res, err := auth.SignIn(as(t, ""), &apiv1.SignInRequest{Username: username, Password: "demo-password"})
		if err != nil {
			t.Fatal(err)
		}
		api.tokens[caller] = res.GetAccessToken()
	}
	return api
}
