package main

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net"
	"os"
	"slices"
	"strconv"
	"testing"
	"time"

	"go.uber.org/mock/gomock"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	gatewaymocks "github.com/vuhn/harness-engineering-demo/api/domain/gateway/mocks"
	"github.com/vuhn/harness-engineering-demo/api/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/infrastructure/jwt"
	"github.com/vuhn/harness-engineering-demo/api/infrastructure/openfga"
	"github.com/vuhn/harness-engineering-demo/api/infrastructure/openfga/openfgatest"
	"github.com/vuhn/harness-engineering-demo/api/infrastructure/postgres/postgrestest"
	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

// dial serves srv on a free port and returns a connection to it.
func dial(t *testing.T, srv *grpc.Server) *grpc.ClientConn {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)
	conn, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

// as is a context that carries the token, or nothing when it is empty.
func as(t *testing.T, token string) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)
	if token == "" {
		return ctx
	}
	return metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+token)
}

// The real handlers, services, authorizer and token check over stand-in stores.
func TestListTenantsEndToEnd(t *testing.T) {
	type listCase struct {
		token      string
		status     string
		allowed    bool
		checkErr   error
		wantCode   codes.Code
		wantTenant []string
	}
	issued, err := jwt.NewTokenIssuer([]byte(testSecret), tokenIssuer, time.Hour, time.Now).IssueToken(context.Background(), "u1")
	if err != nil {
		t.Fatal(err)
	}
	tests := map[string]listCase{
		"a platform admin":     {token: issued.Value, allowed: true, wantCode: codes.OK, wantTenant: []string{"Acme 1/2"}},
		"no token":             {wantCode: codes.Unauthenticated},
		"a forged token":       {token: issued.Value + "x", wantCode: codes.Unauthenticated},
		"not a platform admin": {token: issued.Value, wantCode: codes.PermissionDenied},
		"the check fails":      {token: issued.Value, allowed: true, checkErr: errors.New("down"), wantCode: codes.Unavailable},
		"bad input, no token":  {status: "deleted", wantCode: codes.InvalidArgument},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			users := gatewaymocks.NewMockUserRepository(ctrl)
			access := gatewaymocks.NewMockAccessChecker(ctrl)
			tenants := gatewaymocks.NewMockTenantRepository(ctrl)
			// how often each is read is pinned by the unit tests of the authorizer and the service
			users.EXPECT().FindUserByID(gomock.Any(), "u1").Return(&model.User{ID: "u1", Status: model.UserActive}, nil).AnyTimes()
			access.EXPECT().Check(gomock.Any(), "u1", model.PermissionPlatformTenantList,
				model.Object{Type: model.ObjectPlatform, ID: model.PlatformID}).Return(tc.allowed, tc.checkErr).AnyTimes()
			tenants.EXPECT().ListTenants(gomock.Any(), gomock.Any()).
				Return([]model.Tenant{{ID: "t1", Name: "Acme", Status: model.TenantActive}}, nil).MaxTimes(len(tc.wantTenant))
			tenants.EXPECT().CountMembers(gomock.Any(), []string{"t1"}).
				Return(map[string]model.MemberCounts{"t1": {Admins: 1, Members: 2}}, nil).MaxTimes(len(tc.wantTenant))
			srv, err := newServer(config{tokenSecret: testSecret}, stores{users: users, access: access, tenants: tenants},
				slog.New(slog.DiscardHandler))
			if err != nil {
				t.Fatal(err)
			}

			res, err := adminv1.NewTenantServiceClient(dial(t, srv)).
				ListTenants(as(t, tc.token), &adminv1.ListTenantsRequest{Status: tc.status})

			if got := status.Code(err); got != tc.wantCode {
				t.Errorf("code = %v, want %v (%v)", got, tc.wantCode, err)
			}
			if got := summaries(res.GetTenants()); !slices.Equal(got, tc.wantTenant) {
				t.Errorf("tenants = %q, want %q", got, tc.wantTenant)
			}
		})
	}
}

// summaries is one "name admins/members" line per tenant.
func summaries(tenants []*adminv1.Tenant) []string {
	var lines []string
	for _, t := range tenants {
		lines = append(lines, t.GetName()+" "+strconv.Itoa(int(t.GetTenantAdminCount()))+"/"+strconv.Itoa(int(t.GetMemberCount())))
	}
	return lines
}

// adminAPI is the real composition root over a seeded Postgres and a new
// OpenFGA store in which only admin is a platform admin.
type adminAPI struct {
	db     *sql.DB
	conn   *grpc.ClientConn
	cfg    config
	admin  string // token of the platform admin
	tenant string // token of alice, a tenant_admin and no platform admin
}

func startAdminAPI(t *testing.T) adminAPI {
	t.Helper()
	dsl, err := os.ReadFile("../../openfga/model.fga")
	if err != nil {
		t.Fatal(err)
	}
	fga := openfgatest.NewStore(t, string(dsl))
	url := postgrestest.NewDatabase(t, "../../migrations")
	postgrestest.Seed(t, url, "../../seeds")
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
		UserID: adminID, Relation: model.RelationPlatformAdmin, Object: model.Object{Type: model.ObjectPlatform, ID: model.PlatformID},
	}}}); err != nil {
		t.Fatal(err)
	}
	api := adminAPI{db: db, cfg: config{databaseURL: url, tokenSecret: testSecret, fga: fga}}
	api.conn = api.serve(t, api.cfg)
	auth := apiv1.NewAuthServiceClient(api.conn)
	for username, token := range map[string]*string{"admin": &api.admin, "alice": &api.tenant} {
		res, err := auth.SignIn(as(t, ""), &apiv1.SignInRequest{Username: username, Password: "demo-password"})
		if err != nil {
			t.Fatal(err)
		}
		*token = res.GetAccessToken()
	}
	return api
}

// serve builds a server of cfg and returns a connection to it.
func (adminAPI) serve(t *testing.T, cfg config) *grpc.ClientConn {
	t.Helper()
	srv, closeStore, err := build(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(closeStore)
	return dial(t, srv)
}

func TestIntegrationListTenants(t *testing.T) {
	api := startAdminAPI(t)
	tenants := adminv1.NewTenantServiceClient(api.conn)

	res, err := tenants.ListTenants(as(t, api.admin), &adminv1.ListTenantsRequest{PageSize: 2})
	if err != nil {
		t.Fatal(err)
	}
	next, err := tenants.ListTenants(as(t, api.admin), &adminv1.ListTenantsRequest{PageSize: 2, PageToken: res.GetNextPageToken()})
	if err != nil {
		t.Fatal(err)
	}
	got := append(summaries(res.GetTenants()), summaries(next.GetTenants())...)
	if want := []string{"Acme 1/5", "Globex 1/5", "Initech 1/4"}; !slices.Equal(got, want) || next.GetNextPageToken() != "" {
		t.Errorf("tenants = %q, last token %q, want %q", got, next.GetNextPageToken(), want)
	}

	_, err = tenants.ListTenants(as(t, api.tenant), &adminv1.ListTenantsRequest{})
	if status.Code(err) != codes.PermissionDenied {
		t.Errorf("a tenant admin got %v, want PermissionDenied", err)
	}

	down := api.cfg
	down.fga.APIURL = "http://127.0.0.1:1"
	_, err = adminv1.NewTenantServiceClient(api.serve(t, down)).ListTenants(as(t, api.admin), &adminv1.ListTenantsRequest{})
	if status.Code(err) != codes.Unavailable {
		t.Errorf("with OpenFGA unreachable got %v, want Unavailable", err)
	}

	// a deactivated admin's token is refused on the next request
	if _, err := api.db.Exec("UPDATE users SET status = 'deactivated' WHERE username = 'admin'"); err != nil {
		t.Fatal(err)
	}
	_, err = tenants.ListTenants(as(t, api.admin), &adminv1.ListTenantsRequest{})
	if status.Code(err) != codes.Unauthenticated {
		t.Errorf("a deactivated admin got %v, want Unauthenticated", err)
	}
}

func TestGetTenantEndToEnd(t *testing.T) {
	type viewCase struct {
		token    string
		id       string
		allowed  bool
		tenant   *model.Tenant
		wantCode codes.Code
		wantName string
	}
	issued, err := jwt.NewTokenIssuer([]byte(testSecret), tokenIssuer, time.Hour, time.Now).IssueToken(context.Background(), "u1")
	if err != nil {
		t.Fatal(err)
	}
	const id = "00000002-0000-4000-8000-000000000001"
	acme := &model.Tenant{ID: id, Name: "Acme", Status: model.TenantActive}
	tests := map[string]viewCase{
		"a platform admin": {token: issued.Value, id: id, allowed: true, tenant: acme, wantCode: codes.OK, wantName: "Acme"},
		"unknown":          {token: issued.Value, id: id, allowed: true, wantCode: codes.NotFound},
		"not an id":        {token: issued.Value, id: "acme", wantCode: codes.InvalidArgument},
		"no token":         {id: id, wantCode: codes.Unauthenticated},
		// the same answer whether or not the tenant exists
		"refused, a real tenant":    {token: issued.Value, id: id, tenant: acme, wantCode: codes.PermissionDenied},
		"refused, a made-up tenant": {token: issued.Value, id: id, wantCode: codes.PermissionDenied},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			users := gatewaymocks.NewMockUserRepository(ctrl)
			access := gatewaymocks.NewMockAccessChecker(ctrl)
			tenants := gatewaymocks.NewMockTenantRepository(ctrl)
			users.EXPECT().FindUserByID(gomock.Any(), "u1").Return(&model.User{ID: "u1", Status: model.UserActive}, nil).AnyTimes()
			access.EXPECT().Check(gomock.Any(), "u1", model.PermissionPlatformTenantView,
				model.Object{Type: model.ObjectPlatform, ID: model.PlatformID}).Return(tc.allowed, nil).AnyTimes()
			// that a refused call reads no tenant is pinned by the service's test
			tenants.EXPECT().FindTenant(gomock.Any(), id).Return(tc.tenant, nil).AnyTimes()
			tenants.EXPECT().CountMembers(gomock.Any(), []string{id}).Return(nil, nil).AnyTimes()
			tenants.EXPECT().AssistantEnabled(gomock.Any(), id).Return(false, nil).AnyTimes()
			srv, err := newServer(config{tokenSecret: testSecret}, stores{users: users, access: access, tenants: tenants},
				slog.New(slog.DiscardHandler))
			if err != nil {
				t.Fatal(err)
			}

			res, err := adminv1.NewTenantServiceClient(dial(t, srv)).GetTenant(as(t, tc.token), &adminv1.GetTenantRequest{TenantId: tc.id})

			if status.Code(err) != tc.wantCode || res.GetTenant().GetName() != tc.wantName {
				t.Errorf("GetTenant = %q, %v, want %q, %v", res.GetTenant().GetName(), err, tc.wantName, tc.wantCode)
			}
		})
	}
}

func TestIntegrationGetTenant(t *testing.T) {
	api := startAdminAPI(t)
	tenants := adminv1.NewTenantServiceClient(api.conn)
	const acme = "00000002-0000-4000-8000-000000000001"

	res, err := tenants.GetTenant(as(t, api.admin), &adminv1.GetTenantRequest{TenantId: acme})

	if err != nil || res.GetTenant().GetName() != "Acme" || res.GetTenant().GetMemberCount() != 5 || !res.GetAssistantEnabled() {
		t.Errorf("GetTenant = %v, %v", res, err)
	}
	for _, id := range []string{acme, "00000002-0000-4000-8000-0000000000ff"} {
		if _, err := tenants.GetTenant(as(t, api.tenant), &adminv1.GetTenantRequest{TenantId: id}); status.Code(err) != codes.PermissionDenied {
			t.Errorf("a tenant admin got %v for %s, want PermissionDenied", err, id)
		}
	}
}
