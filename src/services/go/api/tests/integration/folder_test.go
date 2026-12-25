package integration

import (
	"context"
	"fmt"
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/openfga/go-sdk/client"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/openfga"
	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

// The tenants and more items of the fixtures "items", as the API names them.
const (
	acmeID   = "00000002-0000-4000-8000-000000000001"
	globexID = "00000002-0000-4000-8000-000000000002"
	acmeRoot = "00000004-0000-4000-8000-000000000001"
	roadmap  = "00000004-0000-4000-8000-000000000004" // a document in Engineering
	finance  = "00000004-0000-4000-8000-000000000007" // of alice
)

// folderAPI is adminAPI with the fixtures "items" and every tuple they imply.
type folderAPI struct {
	adminAPI
	folders apiv1.FolderServiceClient
}

func startFolderAPI(t *testing.T) folderAPI {
	t.Helper()
	api := startAdminAPI(t, "items")
	if out, err := command(t, "fga-load", fgaEnv(api.url, api.fga)).CombinedOutput(); err != nil {
		t.Fatalf("fga-load = %v\n%s", err, out)
	}
	res, err := apiv1.NewAuthServiceClient(api.conn).SignIn(as(t, ""), &apiv1.SignInRequest{Username: "carol", Password: "demo-password"})
	if err != nil {
		t.Fatal(err)
	}
	api.tokens["carol"] = res.GetAccessToken()
	return folderAPI{adminAPI: api, folders: apiv1.NewFolderServiceClient(api.conn)}
}

// grantRole gives carol a custom role of Acme with this access, as T7 will.
func (a folderAPI) grantRole(t *testing.T, level string) {
	t.Helper()
	c, err := openfga.NewClient(a.fga)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Write(context.Background()).Body(client.ClientWriteRequest{Writes: []client.ClientTupleKey{
		{User: "user:" + carol, Relation: "assignee", Object: "role:r1"},
		{User: "role:r1#assignee", Relation: level, Object: acme},
	}}).Execute(); err != nil {
		t.Fatal(err)
	}
}

// folderCalls calls every folder RPC on the folder, as whoever ctx is.
var folderCalls = map[string]func(ctx context.Context, c apiv1.FolderServiceClient, tenantID, folderID string) error{
	"ListTopFolders": func(ctx context.Context, c apiv1.FolderServiceClient, tenantID, _ string) error {
		_, err := c.ListTopFolders(ctx, &apiv1.ListTopFoldersRequest{TenantId: tenantID})
		return err
	},
	"GetFolder": func(ctx context.Context, c apiv1.FolderServiceClient, tenantID, folderID string) error {
		_, err := c.GetFolder(ctx, &apiv1.GetFolderRequest{TenantId: tenantID, FolderId: folderID})
		return err
	},
	"CreateFolder": func(ctx context.Context, c apiv1.FolderServiceClient, tenantID, folderID string) error {
		_, err := c.CreateFolder(ctx, &apiv1.CreateFolderRequest{TenantId: tenantID, ParentFolderId: folderID, Name: "x"})
		return err
	},
	"RenameFolder": func(ctx context.Context, c apiv1.FolderServiceClient, tenantID, folderID string) error {
		_, err := c.RenameFolder(ctx, &apiv1.RenameFolderRequest{TenantId: tenantID, FolderId: folderID, Name: "x"})
		return err
	},
	"ListFolderChildren": func(ctx context.Context, c apiv1.FolderServiceClient, tenantID, folderID string) error {
		_, err := c.ListFolderChildren(ctx, &apiv1.ListFolderChildrenRequest{TenantId: tenantID, FolderId: folderID})
		return err
	},
}

// Everyone who may not act, on every RPC. A hidden folder is answered like one
// that does not exist, down to the message.
func TestIntegrationFolderRefusals(t *testing.T) {
	type refusalCase struct {
		caller   string
		tenantID string
		folderID string
		wantCode codes.Code
		wantMsg  string
		// anyFolder: also for the RPC that names no folder
		anyFolder bool
	}
	api := startFolderAPI(t)
	tests := map[string]refusalCase{
		"no token":               {tenantID: acmeID, folderID: engineering, wantCode: codes.Unauthenticated, wantMsg: "unauthenticated", anyFolder: true},
		"an outsider":            {caller: "admin", tenantID: acmeID, folderID: engineering, wantCode: codes.NotFound, wantMsg: "not found", anyFolder: true},
		"an unknown tenant":      {caller: "member", tenantID: unknownID, folderID: engineering, wantCode: codes.NotFound, wantMsg: "not found", anyFolder: true},
		"a tenant that is no id": {caller: "member", tenantID: "acme", folderID: engineering, wantCode: codes.InvalidArgument, anyFolder: true},
		"the tenant admin":       {caller: "tenant", tenantID: acmeID, folderID: engineering, wantCode: codes.NotFound, wantMsg: "not found"},
		"another member":         {caller: "carol", tenantID: acmeID, folderID: engineering, wantCode: codes.NotFound, wantMsg: "not found"},
		"an unknown folder":      {caller: "member", tenantID: acmeID, folderID: unknownID, wantCode: codes.NotFound, wantMsg: "not found"},
		"a deleted folder":       {caller: "member", tenantID: acmeID, folderID: old, wantCode: codes.NotFound, wantMsg: "not found"},
		"the hidden root":        {caller: "member", tenantID: acmeID, folderID: acmeRoot, wantCode: codes.NotFound, wantMsg: "not found"},
		"a document":             {caller: "member", tenantID: acmeID, folderID: roadmap, wantCode: codes.NotFound, wantMsg: "not found"},
		"through another tenant": {caller: "member", tenantID: globexID, folderID: engineering, wantCode: codes.NotFound, wantMsg: "not found"},
		"a folder that is no id": {caller: "member", tenantID: acmeID, folderID: "x", wantCode: codes.InvalidArgument},
	}
	for name, tc := range tests {
		for rpc, call := range folderCalls {
			if rpc == "ListTopFolders" && !tc.anyFolder {
				continue // it names no folder
			}
			t.Run(name+"/"+rpc, func(t *testing.T) {
				err := call(as(t, api.tokens[tc.caller]), api.folders, tc.tenantID, tc.folderID)

				e := status.Convert(err)
				if e.Code() != tc.wantCode || (tc.wantMsg != "" && e.Message() != tc.wantMsg) {
					t.Errorf("error = %v %q, want %v %q", e.Code(), e.Message(), tc.wantCode, tc.wantMsg)
				}
			})
		}
	}
}

// Every RPC is refused while OpenFGA cannot be reached.
func TestIntegrationFoldersWithoutOpenFGA(t *testing.T) {
	api := startFolderAPI(t)
	down := api.fga
	down.APIURL = "http://127.0.0.1:1"
	folders := apiv1.NewFolderServiceClient(startAPI(t, api.url, down))
	for rpc, call := range folderCalls {
		t.Run(rpc, func(t *testing.T) {
			if err := call(as(t, api.tokens["member"]), folders, acmeID, engineering); status.Code(err) != codes.Unavailable {
				t.Errorf("error = %v, want Unavailable", err)
			}
		})
	}
}

// Access ends with the next request and comes back.
func TestIntegrationFolderAccessEnds(t *testing.T) {
	type endCase struct {
		end, restore func(ctx context.Context, api folderAPI) error
		wantCode     codes.Code
	}
	sql := func(statement string) func(context.Context, folderAPI) error {
		return func(_ context.Context, api folderAPI) error {
			_, err := api.db.Exec(statement)
			return err
		}
	}
	tests := map[string]endCase{
		"the user is deactivated": {end: sql("UPDATE users SET status = 'deactivated' WHERE username = 'bob'"),
			restore: sql("UPDATE users SET status = 'active' WHERE username = 'bob'"), wantCode: codes.Unauthenticated},
		"the tenant is suspended": {
			end: func(ctx context.Context, api folderAPI) error {
				_, err := adminv1.NewTenantServiceClient(api.conn).SuspendTenant(ctx, &adminv1.SuspendTenantRequest{TenantId: acmeID})
				return err
			},
			restore: func(ctx context.Context, api folderAPI) error {
				_, err := adminv1.NewTenantServiceClient(api.conn).ReactivateTenant(ctx, &adminv1.ReactivateTenantRequest{TenantId: acmeID})
				return err
			}, wantCode: codes.NotFound},
		"the member is removed": {
			end: func(ctx context.Context, api folderAPI) error {
				_, err := adminv1.NewMembershipServiceClient(api.conn).RemoveMember(ctx, &adminv1.RemoveMemberRequest{TenantId: acmeID, UserId: bob})
				return err
			},
			restore: func(ctx context.Context, api folderAPI) error {
				_, err := adminv1.NewMembershipServiceClient(api.conn).AddMember(ctx, &adminv1.AddMemberRequest{TenantId: acmeID, UserId: bob, Role: "member"})
				return err
			}, wantCode: codes.NotFound},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			api := startFolderAPI(t)
			if err := tc.end(as(t, api.tokens["admin"]), api); err != nil {
				t.Fatal(err)
			}
			for rpc, call := range folderCalls {
				if err := call(as(t, api.tokens["member"]), api.folders, acmeID, engineering); status.Code(err) != tc.wantCode {
					t.Errorf("%s = %v, want %v", rpc, err, tc.wantCode)
				}
			}
			if err := tc.restore(as(t, api.tokens["admin"]), api); err != nil {
				t.Fatal(err)
			}
			if err := folderCalls["GetFolder"](as(t, api.tokens["member"]), api.folders, acmeID, engineering); err != nil {
				t.Errorf("after it was restored: %v", err)
			}
		})
	}
}

func item(id, kind, name, contentType string, size int32) *apiv1.Item {
	return &apiv1.Item{Id: id, Kind: kind, Name: name, ContentType: contentType, SizeBytes: size}
}

// Who sees what, at the top level and inside a folder.
func TestIntegrationBrowseFolders(t *testing.T) {
	type browseCase struct {
		caller   string
		tenantID string
		folderID string // empty for the top level
		want     []*apiv1.Item
	}
	api := startFolderAPI(t)
	tests := map[string]browseCase{
		"the owner's top level":    {caller: "member", tenantID: acmeID, want: []*apiv1.Item{item(engineering, "folder", "Engineering", "", 0)}},
		"the tenant admin's own":   {caller: "tenant", tenantID: acmeID, want: []*apiv1.Item{item(finance, "folder", "Finance", "", 0)}},
		"a member without folders": {caller: "carol", tenantID: acmeID},
		"in another tenant":        {caller: "member", tenantID: globexID, want: []*apiv1.Item{item(plans, "folder", "Plans", "", 0)}},
		"folders before documents": {caller: "member", tenantID: acmeID, folderID: engineering,
			want: []*apiv1.Item{item(design, "folder", "Design", "", 0), item(roadmap, "document", "roadmap.md", "text/markdown", 10240)}},
		"an empty folder": {caller: "tenant", tenantID: acmeID, folderID: finance},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got, next, err := listAll(as(t, api.tokens[tc.caller]), api.folders, tc.tenantID, tc.folderID, 0, "")

			if diff := cmp.Diff(tc.want, got, protocmp.Transform(), protocmp.IgnoreFields(&apiv1.Item{}, "updated_at")); diff != "" || err != nil || next != "" {
				t.Errorf("items (-want +got):\n%s\nnext = %q, error = %v", diff, next, err)
			}
		})
	}
}

// listAll is one page of a folder, or of the top level when it names none.
func listAll(ctx context.Context, c apiv1.FolderServiceClient, tenantID, folderID string, size int32, token string) ([]*apiv1.Item, string, error) {
	if folderID == "" {
		res, err := c.ListTopFolders(ctx, &apiv1.ListTopFoldersRequest{TenantId: tenantID, PageSize: size, PageToken: token})
		return res.GetItems(), res.GetNextPageToken(), err
	}
	res, err := c.ListFolderChildren(ctx, &apiv1.ListFolderChildrenRequest{TenantId: tenantID, FolderId: folderID, PageSize: size, PageToken: token})
	return res.GetItems(), res.GetNextPageToken(), err
}

// OpenFGA decides on each item: one whose tuples are missing is skipped, never
// named by a page token and never counted.
func TestIntegrationHiddenItemsArePagedOver(t *testing.T) {
	api := startFolderAPI(t)
	c, err := openfga.NewClient(api.fga)
	if err != nil {
		t.Fatal(err)
	}
	var tuples []client.ClientTupleKey
	var want []string
	for i := range 60 {
		id := fmt.Sprintf("00000004-0000-4000-8000-%012d", 1000+i)
		name := fmt.Sprintf("n%02d", i)
		if _, err := api.db.Exec("INSERT INTO document_items (tenant_id, id, kind, name, created_by) VALUES ($1, $2, 'folder', $3, $4)", acmeID, id, name, bob); err != nil {
			t.Fatal(err)
		}
		if _, err := api.db.Exec("INSERT INTO document_item_paths (tenant_id, ancestor_id, descendant_id, depth) VALUES ($1, $2, $2, 0), ($1, $3, $2, 1)", acmeID, id, design); err != nil {
			t.Fatal(err)
		}
		if i%2 == 0 { // the others have no tuple
			tuples = append(tuples, client.ClientTupleKey{User: acme, Relation: "tenant", Object: "folder:" + id},
				client.ClientTupleKey{User: "folder:" + design, Relation: "parent", Object: "folder:" + id})
			want = append(want, name)
		}
	}
	if _, err := c.Write(context.Background()).Body(client.ClientWriteRequest{Writes: tuples}).Execute(); err != nil {
		t.Fatal(err)
	}
	want = append(want, "sketch.pdf")

	var got []string
	pages, token := 0, ""
	for {
		items, next, err := listAll(as(t, api.tokens["member"]), api.folders, acmeID, design, 7, token)
		if err != nil {
			t.Fatal(err)
		}
		for _, i := range items {
			got = append(got, i.GetName())
		}
		pages++
		if token = next; token == "" {
			break
		}
	}

	if diff := cmp.Diff(want, got); diff != "" || pages != 5 {
		t.Errorf("%d pages, want 5 (-want +got):\n%s", pages, diff)
	}
}

func TestIntegrationGetFolder(t *testing.T) {
	type getCase struct {
		role   string
		caller string
		want   *apiv1.Folder
	}
	owner := &apiv1.UserRef{UserId: bob, DisplayName: "Bob"}
	above := []*apiv1.ItemAncestor{{Id: engineering, Name: "Engineering"}}
	tests := map[string]getCase{
		"the owner": {role: "content_viewer", caller: "member", want: &apiv1.Folder{Id: design, Name: "Design", Owner: owner, Ancestors: above,
			AllowedActions: []string{"create", "edit", "move", "delete"}}},
		"a role with view": {role: "content_viewer", caller: "carol", want: &apiv1.Folder{Id: design, Name: "Design", Owner: owner, Ancestors: above}},
		"a role with edit": {role: "content_editor", caller: "carol", want: &apiv1.Folder{Id: design, Name: "Design", Owner: owner, Ancestors: above,
			AllowedActions: []string{"edit", "delete"}}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			api := startFolderAPI(t)
			api.grantRole(t, tc.role)

			got, err := api.folders.GetFolder(as(t, api.tokens[tc.caller]), &apiv1.GetFolderRequest{TenantId: acmeID, FolderId: design})

			if diff := cmp.Diff(tc.want, got.GetFolder(), protocmp.Transform(),
				protocmp.IgnoreFields(&apiv1.Folder{}, "created_at", "updated_at")); diff != "" || err != nil {
				t.Errorf("GetFolder (-want +got):\n%s\nerror = %v", diff, err)
			}
			if got.GetFolder().GetCreatedAt().AsTime().Year() != 2026 || got.GetFolder().GetUpdatedAt().AsTime().Day() != 2 {
				t.Errorf("times = %v, %v", got.GetFolder().GetCreatedAt(), got.GetFolder().GetUpdatedAt())
			}
		})
	}
}

// create is a new folder in Acme.
func (a folderAPI) create(t *testing.T, caller, parentID, name string) *apiv1.Folder {
	t.Helper()
	res, err := a.folders.CreateFolder(as(t, a.tokens[caller]), &apiv1.CreateFolderRequest{TenantId: acmeID, ParentFolderId: parentID, Name: name})
	if err != nil {
		t.Fatalf("create %q: %v", name, err)
	}
	return res.GetFolder()
}

// names are what the caller sees in a folder, or at the top level.
func (a folderAPI) names(t *testing.T, caller, folderID string) []string {
	t.Helper()
	items, _, err := listAll(as(t, a.tokens[caller]), a.folders, acmeID, folderID, 100, "")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, i := range items {
		got = append(got, i.GetName())
	}
	return got
}

// A member creates folders of their own, nested, with names that repeat. The
// answer is what GetFolder answers next, and nobody else sees them.
func TestIntegrationCreateAndRenameFolder(t *testing.T) {
	api := startFolderAPI(t)
	top := api.create(t, "member", "", "Engineering") // as the one that exists
	inside := api.create(t, "member", top.GetId(), "Inside")
	renamed, err := api.folders.RenameFolder(as(t, api.tokens["member"]),
		&apiv1.RenameFolderRequest{TenantId: acmeID, FolderId: inside.GetId(), Name: "Engineering"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := api.folders.GetFolder(as(t, api.tokens["member"]), &apiv1.GetFolderRequest{TenantId: acmeID, FolderId: inside.GetId()})
	if err != nil {
		t.Fatal(err)
	}

	want := &apiv1.Folder{Id: inside.GetId(), Name: "Engineering", Owner: &apiv1.UserRef{UserId: bob, DisplayName: "Bob"},
		Ancestors: []*apiv1.ItemAncestor{{Id: top.GetId(), Name: "Engineering"}}, AllowedActions: []string{"create", "edit", "move", "delete"}}
	if diff := cmp.Diff(want, renamed.GetFolder(), protocmp.Transform(), protocmp.IgnoreFields(&apiv1.Folder{}, "created_at", "updated_at")); diff != "" {
		t.Errorf("RenameFolder (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(renamed.GetFolder(), got.GetFolder(), protocmp.Transform()); diff != "" {
		t.Errorf("GetFolder after it (-want +got):\n%s", diff)
	}
	if got := api.names(t, "member", ""); !slices.Equal(got, []string{"Engineering", "Engineering"}) {
		t.Errorf("bob's top level = %q", got)
	}
	if got := api.names(t, "carol", ""); got != nil {
		t.Errorf("carol's top level = %q, want nothing", got)
	}
}

// What a custom role with access to content still may not do.
func TestIntegrationFolderRolesAreRefused(t *testing.T) {
	type roleCase struct {
		role, rpc string
		wantCode  codes.Code
	}
	tests := map[string]roleCase{
		"view does not create inside": {role: "content_viewer", rpc: "CreateFolder", wantCode: codes.PermissionDenied},
		"edit does not create inside": {role: "content_editor", rpc: "CreateFolder", wantCode: codes.PermissionDenied},
		"view does not rename":        {role: "content_viewer", rpc: "RenameFolder", wantCode: codes.PermissionDenied},
		"edit renames":                {role: "content_editor", rpc: "RenameFolder", wantCode: codes.OK},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			api := startFolderAPI(t)
			api.grantRole(t, tc.role)

			err := folderCalls[tc.rpc](as(t, api.tokens["carol"]), api.folders, acmeID, design)

			if status.Code(err) != tc.wantCode {
				t.Errorf("error = %v, want %v", err, tc.wantCode)
			}
		})
	}
}

// chain creates folders of bob one inside the other and returns them, the first
// one inside parentID.
func (a folderAPI) chain(t *testing.T, parentID string, length int) []string {
	t.Helper()
	var ids []string
	for i := range length {
		parentID = a.create(t, "member", parentID, fmt.Sprintf("level %d", i+1)).GetId()
		ids = append(ids, parentID)
	}
	return ids
}

// The deepest folder can be used, and the next one is a clear refusal.
func TestIntegrationFolderDepth(t *testing.T) {
	api := startFolderAPI(t)
	ids := api.chain(t, "", 32)

	got, err := api.folders.GetFolder(as(t, api.tokens["member"]), &apiv1.GetFolderRequest{TenantId: acmeID, FolderId: ids[31]})
	if err != nil || len(got.GetFolder().GetAncestors()) != 31 {
		t.Errorf("level 32 = %d ancestors, %v, want 31", len(got.GetFolder().GetAncestors()), err)
	}
	_, err = api.folders.CreateFolder(as(t, api.tokens["member"]), &apiv1.CreateFolderRequest{TenantId: acmeID, ParentFolderId: ids[31], Name: "x"})
	if reason(err) != "tree_too_deep" || status.Code(err) != codes.FailedPrecondition {
		t.Errorf("level 33 = %v, want tree_too_deep", err)
	}
	if got := api.names(t, "member", ids[31]); got != nil {
		t.Errorf("inside level 32 = %q, want nothing", got)
	}
}

// reason is the error code of api, or "".
func reason(err error) string {
	for _, detail := range status.Convert(err).Details() {
		if info, ok := detail.(*errdetails.ErrorInfo); ok {
			return info.GetReason()
		}
	}
	return ""
}

// A folder whose tuples OpenFGA refuses is not kept.
func TestIntegrationFolderWriteFailureRollsBack(t *testing.T) {
	api := startFolderAPI(t)
	conn, writes := startRefusingWrites(t, api.adminAPI)
	before := count(t, api.adminAPI, "SELECT count(*) FROM document_items")

	_, err := apiv1.NewFolderServiceClient(conn).CreateFolder(as(t, api.tokens["member"]),
		&apiv1.CreateFolderRequest{TenantId: acmeID, ParentFolderId: engineering, Name: "x"})

	if status.Code(err) != codes.Unavailable || writes.Load() == 0 {
		t.Errorf("error = %v after %d writes, want Unavailable after one", err, writes.Load())
	}
	if got := count(t, api.adminAPI, "SELECT count(*) FROM document_items"); got != before {
		t.Errorf("items = %d, want %d", got, before)
	}
}
