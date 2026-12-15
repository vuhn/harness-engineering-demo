package integration

import (
	"context"
	"database/sql"
	"os"
	"strconv"
	"testing"

	"google.golang.org/grpc"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/openfga"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/openfga/openfgatest"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/postgres/postgrestest"
	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

// adminAPI is the api command over a seeded Postgres and a new OpenFGA store in
// which only admin is a platform admin.
type adminAPI struct {
	db     *sql.DB
	conn   *grpc.ClientConn
	url    string
	fga    openfga.Config
	admin  string // token of the platform admin
	tenant string // token of alice, a tenant_admin and no platform admin
	member string // token of bob, a member
}

func startAdminAPI(t *testing.T) adminAPI {
	t.Helper()
	dsl, err := os.ReadFile(moduleDir + "/openfga/model.fga")
	if err != nil {
		t.Fatal(err)
	}
	fga := openfgatest.NewStore(t, string(dsl))
	url := postgrestest.NewDatabase(t, moduleDir+"/migrations")
	postgrestest.Seed(t, url, moduleDir+"/seeds")
	db, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	var adminID string
	if err := db.QueryRow("SELECT id FROM users WHERE username = 'admin'").Scan(&adminID); err != nil {
		t.Fatal(err)
	}
	client, err := openfga.NewClient(fga)
	if err != nil {
		t.Fatal(err)
	}
	if err := openfga.NewAccessWriter(client).Apply(context.Background(), model.AccessChange{Writes: []model.AccessTuple{{
		UserID: adminID, Relation: model.RelationPlatformAdmin, Object: model.PlatformObject,
	}}}); err != nil {
		t.Fatal(err)
	}
	api := adminAPI{db: db, url: url, fga: fga, conn: startAPI(t, url, fga)}
	auth := apiv1.NewAuthServiceClient(api.conn)
	for username, token := range map[string]*string{"admin": &api.admin, "alice": &api.tenant, "bob": &api.member} {
		res, err := auth.SignIn(as(t, ""), &apiv1.SignInRequest{Username: username, Password: "demo-password"})
		if err != nil {
			t.Fatal(err)
		}
		*token = res.GetAccessToken()
	}
	return api
}

// summaries is one "name admins/members" line per tenant.
func summaries(tenants []*adminv1.Tenant) []string {
	var lines []string
	for _, t := range tenants {
		lines = append(lines, t.GetName()+" "+strconv.Itoa(int(t.GetTenantAdminCount()))+"/"+strconv.Itoa(int(t.GetMemberCount())))
	}
	return lines
}

func usernames(users []*adminv1.User) []string {
	var names []string
	for _, u := range users {
		names = append(names, u.GetUsername())
	}
	return names
}
