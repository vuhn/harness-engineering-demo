package openfga_test

import (
	"context"
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/openfga/go-sdk/client"

	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/openfga"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/openfga/openfgatest"
)

// newModelStore returns a client on a throwaway store that holds the model and
// the tuples.
func newModelStore(t *testing.T, tuples []client.ClientTupleKey) *client.OpenFgaClient {
	t.Helper()
	dsl, err := os.ReadFile(modelFile)
	if err != nil {
		t.Fatal(err)
	}
	c, err := openfga.NewClient(openfgatest.NewStore(t, string(dsl)))
	if err != nil {
		t.Fatal(err)
	}
	for batch := range slices.Chunk(tuples, 100) { // the most one Write takes
		if _, err := c.Write(t.Context()).Body(client.ClientWriteRequest{Writes: batch}).Execute(); err != nil {
			t.Fatal(err)
		}
	}
	return c
}

func tuple(user, relation, object string) client.ClientTupleKey {
	return client.ClientTupleKey{User: user, Relation: relation, Object: object}
}

// allowedKeys returns which of the keys the user holds on the object.
func allowedKeys(t *testing.T, c *client.OpenFgaClient, user, object string, keys []string, contextual ...client.ClientTupleKey) []string {
	t.Helper()
	var got []string
	for _, key := range keys {
		res, err := c.Check(context.Background()).Body(client.ClientCheckRequest{
			User: user, Relation: key, Object: object, ContextualTuples: contextual,
		}).Execute()
		if err != nil {
			t.Fatalf("check %s: %v", key, err)
		}
		if res.GetAllowed() {
			got = append(got, key)
		}
	}
	return got
}

// Who may do what with content. In tenant "live": ann made folder "top" with
// "sub" and the document "doc" inside; bea is a plain member; tom is the
// tenant_admin, who owns the folder "office"; vic and eve hold a role with view
// and with edit; ned holds one without a level. Two users left the tenant: gil
// still holds the edit role, gus still owns the folder "left" and a document in
// it. Tenant "frozen" is suspended.
func TestIntegrationContentChecks(t *testing.T) {
	c := newModelStore(t, []client.ClientTupleKey{
		tuple("user:root", "platform_admin", "platform:main"),
		tuple("user:*", "active", "tenant:live"),
		tuple("user:ann", "member", "tenant:live"),
		tuple("user:bea", "member", "tenant:live"),
		tuple("user:tom", "tenant_admin", "tenant:live"),
		tuple("user:vic", "member", "tenant:live"),
		tuple("user:eve", "member", "tenant:live"),
		tuple("user:ned", "member", "tenant:live"),
		tuple("user:vic", "assignee", "role:viewers"),
		tuple("user:eve", "assignee", "role:editors"),
		tuple("user:ned", "assignee", "role:unset"),
		tuple("user:gil", "assignee", "role:editors"),
		tuple("role:viewers#assignee", "content_viewer", "tenant:live"),
		tuple("role:editors#assignee", "content_editor", "tenant:live"),
		tuple("tenant:live", "tenant", "folder:top"),
		tuple("user:ann", "owner", "folder:top"),
		tuple("tenant:live", "tenant", "folder:sub"),
		tuple("folder:top", "parent", "folder:sub"),
		tuple("tenant:live", "tenant", "document:doc"),
		tuple("folder:sub", "parent", "document:doc"),
		tuple("tenant:live", "tenant", "folder:left"),
		tuple("user:gus", "owner", "folder:left"),
		tuple("tenant:live", "tenant", "document:gone"),
		tuple("user:gus", "owner", "document:gone"),
		tuple("folder:left", "parent", "document:gone"),
		tuple("tenant:live", "tenant", "folder:office"),
		tuple("user:tom", "owner", "folder:office"),
		tuple("tenant:live", "tenant", "document:memo"),
		tuple("folder:office", "parent", "document:memo"),

		// the same people in a suspended tenant
		tuple("user:ann", "member", "tenant:frozen"),
		tuple("user:eve", "member", "tenant:frozen"),
		tuple("role:frozen#assignee", "content_editor", "tenant:frozen"),
		tuple("user:eve", "assignee", "role:frozen"),
		tuple("tenant:frozen", "tenant", "folder:cold"),
		tuple("user:ann", "owner", "folder:cold"),
		tuple("tenant:frozen", "tenant", "document:ice"),
		tuple("folder:cold", "parent", "document:ice"),

		// another active tenant, where vic and eve are members without a role
		tuple("user:*", "active", "tenant:other"),
		tuple("user:zoe", "member", "tenant:other"),
		tuple("user:vic", "member", "tenant:other"),
		tuple("user:eve", "member", "tenant:other"),
		tuple("tenant:other", "tenant", "folder:far"),
		tuple("user:zoe", "owner", "folder:far"),
		tuple("tenant:other", "tenant", "document:away"),
		tuple("folder:far", "parent", "document:away"),
	})
	folderKeys, documentKeys := listedKeys(t, "folder"), listedKeys(t, "document")
	folderView := []string{"tenant.folder.view"}
	folderEdit := []string{"tenant.folder.delete", "tenant.folder.edit", "tenant.folder.view"}
	documentView := []string{"tenant.document.comment.create", "tenant.document.comment.view", "tenant.document.view"}
	documentEdit := []string{"tenant.document.comment.create", "tenant.document.comment.view",
		"tenant.document.delete", "tenant.document.edit", "tenant.document.view"}

	type contentCase struct {
		user         string
		folder       string
		wantFolder   []string
		document     string
		wantDocument []string
	}
	tests := map[string]contentCase{
		"the owner, through the folder above": {user: "user:ann", folder: "folder:sub", wantFolder: folderKeys,
			document: "document:doc", wantDocument: documentKeys},
		"a role with view": {user: "user:vic", folder: "folder:sub", wantFolder: folderView,
			document: "document:doc", wantDocument: documentView},
		"a role with edit": {user: "user:eve", folder: "folder:sub", wantFolder: folderEdit,
			document: "document:doc", wantDocument: documentEdit},
		"a role without a level": {user: "user:ned", folder: "folder:sub", document: "document:doc"},
		"a plain member":         {user: "user:bea", folder: "folder:sub", document: "document:doc"},
		"the tenant admin":       {user: "user:tom", folder: "folder:sub", document: "document:doc"},
		"the tenant admin, on their own content": {user: "user:tom", folder: "folder:office", wantFolder: folderKeys,
			document: "document:memo", wantDocument: documentKeys},
		"a platform admin":                       {user: "user:root", folder: "folder:sub", document: "document:doc"},
		"an outsider":                            {user: "user:nobody", folder: "folder:sub", document: "document:doc"},
		"a role holder who left the tenant":      {user: "user:gil", folder: "folder:sub", document: "document:doc"},
		"an owner who left the tenant":           {user: "user:gus", folder: "folder:left", document: "document:gone"},
		"the owner in a suspended tenant":        {user: "user:ann", folder: "folder:cold", document: "document:ice"},
		"a role with edit, suspended tenant":     {user: "user:eve", folder: "folder:cold", document: "document:ice"},
		"a role with view, in another tenant":    {user: "user:vic", folder: "folder:far", document: "document:away"},
		"a role with edit, in another tenant":    {user: "user:eve", folder: "folder:far", document: "document:away"},
		"an owner, on content of someone else's": {user: "user:zoe", folder: "folder:sub", document: "document:doc"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := allowedKeys(t, c, tc.user, tc.folder, folderKeys); !slices.Equal(got, tc.wantFolder) {
				t.Errorf("on %s: allowed %v, want %v", tc.folder, got, tc.wantFolder)
			}
			if got := allowedKeys(t, c, tc.user, tc.document, documentKeys); !slices.Equal(got, tc.wantDocument) {
				t.Errorf("on %s: allowed %v, want %v", tc.document, got, tc.wantDocument)
			}
		})
	}

	// A custom role gives access to content and to nothing else: its holder has the
	// tenant keys of a plain member (the assistant is off here).
	type tenantCase struct {
		user string
		want []string
	}
	memberKeys := []string{"tenant.folder.create", "tenant.member.list", "tenant.profile.view"}
	holders := map[string]tenantCase{
		"tenant keys of a role with view":                  {user: "user:vic", want: memberKeys},
		"tenant keys of a role with edit":                  {user: "user:eve", want: memberKeys},
		"tenant keys of a role without a level":            {user: "user:ned", want: memberKeys},
		"tenant keys of a role holder who left the tenant": {user: "user:gil"},
		"tenant keys of an owner who left the tenant":      {user: "user:gus"},
	}
	for name, tc := range holders {
		t.Run(name, func(t *testing.T) {
			if got := allowedKeys(t, c, tc.user, "tenant:live", listedKeys(t, "tenant")); !slices.Equal(got, tc.want) {
				t.Errorf("allowed = %v, want %v", got, tc.want)
			}
		})
	}

	// The author is named only in the check itself.
	type authorCase struct {
		user string
		want []string
	}
	const deleteComment = "tenant.document.comment.delete"
	authors := map[string]authorCase{
		"an author who may view":            {user: "user:vic", want: []string{deleteComment}},
		"an author who may no longer view":  {user: "user:bea"},
		"an author who left the tenant":     {user: "user:gil"},
		"an author who is the tenant admin": {user: "user:tom"},
	}
	for name, tc := range authors {
		t.Run(name, func(t *testing.T) {
			got := allowedKeys(t, c, tc.user, "document:doc", []string{deleteComment}, tuple(tc.user, "comment_author", "document:doc"))
			if !slices.Equal(got, tc.want) {
				t.Errorf("allowed = %v, want %v", got, tc.want)
			}
		})
	}
}

// The deepest tree allowed: 31 nested folders and documents at level 32, with the
// tuples the api writes for each item. OpenFGA walks the whole chain for a caller
// who does not own it, which its default depth limit refuses for some of them
// (infra/compose.yaml raises it).
func TestIntegrationGreatestDepth(t *testing.T) {
	const levels = 31
	tuples := []client.ClientTupleKey{
		tuple("user:*", "active", "tenant:live"),
		tuple("user:ann", "member", "tenant:live"),
		tuple("user:bea", "member", "tenant:live"),
		tuple("user:vic", "member", "tenant:live"),
		tuple("user:vic", "assignee", "role:viewers"),
		tuple("role:viewers#assignee", "content_viewer", "tenant:live"),
		tuple("user:ann", "owner", "folder:l1"),
		tuple("tenant:live", "tenant", "folder:l1"),
	}
	for level := 2; level <= levels; level++ {
		folder := fmt.Sprintf("folder:l%d", level)
		tuples = append(tuples, tuple("tenant:live", "tenant", folder), tuple("user:ann", "owner", folder),
			tuple(fmt.Sprintf("folder:l%d", level-1), "parent", folder))
	}
	// as many documents as one batch holds
	const batch = 50
	for i := range batch {
		document := fmt.Sprintf("document:d%d", i)
		tuples = append(tuples, tuple("tenant:live", "tenant", document), tuple("user:ann", "owner", document),
			tuple(fmt.Sprintf("folder:l%d", levels), "parent", document))
	}
	c := newModelStore(t, tuples)

	type depthCase struct {
		user string
		want bool
	}
	tests := map[string]depthCase{
		"the owner":        {user: "user:ann", want: true},
		"a role with view": {user: "user:vic", want: true},
		"a plain member":   {user: "user:bea"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			const key = "tenant.document.view"
			one, err := c.Check(t.Context()).Body(client.ClientCheckRequest{User: tc.user, Relation: key, Object: "document:d0"}).Execute()
			if err != nil {
				t.Fatalf("Check: %v", err)
			}
			if one.GetAllowed() != tc.want {
				t.Errorf("Check = %v, want %v", one.GetAllowed(), tc.want)
			}

			var checks []client.ClientBatchCheckItem
			for i := range batch {
				checks = append(checks, client.ClientBatchCheckItem{
					User: tc.user, Relation: key, Object: fmt.Sprintf("document:d%d", i), CorrelationId: fmt.Sprintf("d%d", i),
				})
			}
			res, err := c.BatchCheck(t.Context()).Body(client.ClientBatchCheckRequest{Checks: checks}).Execute()
			if err != nil {
				t.Fatalf("BatchCheck: %v", err)
			}
			answers := res.GetResult()
			if len(answers) != batch {
				t.Fatalf("BatchCheck answered %d of %d", len(answers), batch)
			}
			for id, answer := range answers {
				if answer.HasError() || answer.GetAllowed() != tc.want {
					t.Errorf("BatchCheck %s = %v, error %v, want %v", id, answer.GetAllowed(), answer.Error, tc.want)
				}
			}
		})
	}
}
