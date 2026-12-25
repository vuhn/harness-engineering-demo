package main

import (
	"slices"
	"strings"
	"testing"

	"google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"

	// Registers the admin schemas; the sign-in ones come with main's apiv1.
	_ "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
)

// contractFiles returns every compiled schema of the api's packages, so a new
// proto file is checked without being listed here.
func contractFiles() []protoreflect.FileDescriptor {
	var files []protoreflect.FileDescriptor
	protoregistry.GlobalFiles.RangeFiles(func(f protoreflect.FileDescriptor) bool {
		if strings.HasPrefix(string(f.Package()), "vuhn.demo.api.") {
			files = append(files, f)
		}
		return true
	})
	return files
}

// routeOf describes the REST binding of m: method, path, the body mapping if
// any, and a mark for extra bindings, which the design has none of.
func routeOf(m protoreflect.MethodDescriptor) string {
	rule, _ := proto.GetExtension(m.Options(), annotations.E_Http).(*annotations.HttpRule)
	var route string
	switch p := rule.GetPattern().(type) {
	case *annotations.HttpRule_Get:
		route = "GET " + p.Get
	case *annotations.HttpRule_Post:
		route = "POST " + p.Post
	case *annotations.HttpRule_Put:
		route = "PUT " + p.Put
	case *annotations.HttpRule_Patch:
		route = "PATCH " + p.Patch
	case *annotations.HttpRule_Delete:
		route = "DELETE " + p.Delete
	}
	if body := rule.GetBody(); body != "" {
		route += " body=" + body
	}
	if len(rule.GetAdditionalBindings()) > 0 {
		route += " +additional_bindings"
	}
	return route
}

// The routes of the system designs of platform-admin and documents-management,
// "API contract". Admin RPCs are in the admin package, the others are not.
func TestContractRoutes(t *testing.T) {
	const (
		tenants = "vuhn.demo.api.admin.v1.TenantService."
		members = "vuhn.demo.api.admin.v1.MembershipService."
		users   = "vuhn.demo.api.admin.v1.UserService."
		admins  = "vuhn.demo.api.admin.v1.PlatformAdminService."
		tenant  = "/v1/platform/tenants/{tenant_id}"
		user    = "/v1/platform/users/{user_id}"

		core     = "vuhn.demo.api.v1."
		inside   = "/v1/tenants/{tenant_id}"
		role     = inside + "/roles/{role_id}"
		folder   = inside + "/folders/{folder_id}"
		document = inside + "/documents/{document_id}"
	)
	want := map[string]string{
		"vuhn.demo.api.v1.AuthService.SignIn": "POST /v1/auth/login body=*",

		tenants + "CreateTenant":       "POST /v1/platform/tenants body=*",
		tenants + "ListTenants":        "GET /v1/platform/tenants",
		tenants + "GetTenant":          "GET " + tenant,
		tenants + "ListTenantMembers":  "GET " + tenant + "/members",
		tenants + "RenameTenant":       "PATCH " + tenant + " body=*",
		tenants + "SuspendTenant":      "POST " + tenant + ":suspend body=*",
		tenants + "ReactivateTenant":   "POST " + tenant + ":reactivate body=*",
		tenants + "DeleteTenant":       "POST " + tenant + ":delete body=*",
		tenants + "SetTenantAssistant": "PUT " + tenant + "/assistant body=*",

		members + "AddMember":        "POST " + tenant + "/members body=*",
		members + "ChangeMemberRole": "PATCH " + tenant + "/members/{user_id} body=*",
		members + "RemoveMember":     "DELETE " + tenant + "/members/{user_id}",

		users + "CreateUser":     "POST /v1/platform/users body=*",
		users + "ListUsers":      "GET /v1/platform/users",
		users + "GetUser":        "GET " + user,
		users + "EditUser":       "PATCH " + user + " body=*",
		users + "DeactivateUser": "POST " + user + ":deactivate body=*",
		users + "ReactivateUser": "POST " + user + ":reactivate body=*",

		admins + "GrantPlatformAdmin":  "PUT /v1/platform/admins/{user_id}",
		admins + "RevokePlatformAdmin": "DELETE /v1/platform/admins/{user_id}",

		core + "TenantService.ListMyTenants": "GET /v1/tenants",

		core + "MemberService.ListMembers":      "GET " + inside + "/members",
		core + "MemberService.ChangeMemberRole": "PATCH " + inside + "/members/{user_id} body=*",

		core + "RoleService.CreateRole": "POST " + inside + "/roles body=*",
		core + "RoleService.ListRoles":  "GET " + inside + "/roles",
		core + "RoleService.GetRole":    "GET " + role,
		core + "RoleService.EditRole":   "PATCH " + role + " body=*",
		core + "RoleService.DeleteRole": "DELETE " + role,

		core + "FolderService.ListTopFolders":     "GET " + inside + "/folders",
		core + "FolderService.CreateFolder":       "POST " + inside + "/folders body=*",
		core + "FolderService.GetFolder":          "GET " + folder,
		core + "FolderService.ListFolderChildren": "GET " + folder + "/children",
		core + "FolderService.RenameFolder":       "PATCH " + folder + " body=*",
		core + "FolderService.MoveFolder":         "POST " + folder + ":move body=*",
		core + "FolderService.DeleteFolder":       "DELETE " + folder,

		core + "UploadService.RequestUpload":  "POST " + inside + "/uploads body=*",
		core + "UploadService.CompleteUpload": "POST " + inside + "/uploads/{upload_id}:complete body=*",

		core + "DocumentService.SearchDocuments":     "GET " + inside + "/documents",
		core + "DocumentService.GetDocument":         "GET " + document,
		core + "DocumentService.GetDocumentLink":     "GET " + document + "/link",
		core + "DocumentService.RenameDocument":      "PATCH " + document + " body=*",
		core + "DocumentService.MoveDocument":        "POST " + document + ":move body=*",
		core + "DocumentService.DeleteDocument":      "DELETE " + document,
		core + "DocumentService.SetDocumentTags":     "PUT " + document + "/tags body=*",
		core + "DocumentService.SetDocumentMetadata": "PUT " + document + "/metadata body=*",
		core + "DocumentService.SuggestTags":         "GET " + inside + "/tags",

		core + "CommentService.ListComments":  "GET " + document + "/comments",
		core + "CommentService.AddComment":    "POST " + document + "/comments body=*",
		core + "CommentService.DeleteComment": "DELETE " + document + "/comments/{comment_id}",
	}

	got := map[string]string{}
	for _, f := range contractFiles() {
		for i := range f.Services().Len() {
			methods := f.Services().Get(i).Methods()
			for j := range methods.Len() {
				got[string(methods.Get(j).FullName())] = routeOf(methods.Get(j))
			}
		}
	}

	for name, route := range want {
		if got[name] != route {
			t.Errorf("%s: route %q, want %q", name, got[name], route)
		}
	}
	for name := range got {
		if _, ok := want[name]; !ok {
			t.Errorf("%s is not in the designed contract", name)
		}
	}
}

// secretFields returns the fields of m, at any depth, whose name says they carry
// a password or a hash.
func secretFields(m protoreflect.MessageDescriptor, seen []protoreflect.FullName) []string {
	if slices.Contains(seen, m.FullName()) {
		return nil
	}
	seen = append(seen, m.FullName())
	var found []string
	for i := range m.Fields().Len() {
		f := m.Fields().Get(i)
		if name := string(f.Name()); strings.Contains(name, "password") || strings.Contains(name, "hash") {
			found = append(found, string(f.FullName()))
		}
		if f.Message() != nil {
			found = append(found, secretFields(f.Message(), seen)...)
		}
	}
	return found
}

// AC10: no answer carries a password or hash.
func TestContractResponsesHaveNoSecrets(t *testing.T) {
	for _, f := range contractFiles() {
		for i := range f.Services().Len() {
			methods := f.Services().Get(i).Methods()
			for j := range methods.Len() {
				if found := secretFields(methods.Get(j).Output(), nil); len(found) > 0 {
					t.Errorf("%s answers with %v", methods.Get(j).FullName(), found)
				}
			}
		}
	}
}

func TestSecretFieldsCatchesNestedViolation(t *testing.T) {
	message := descriptorpb.FieldDescriptorProto_TYPE_MESSAGE.Enum()
	text := descriptorpb.FieldDescriptorProto_TYPE_STRING.Enum()
	f, err := protodesc.NewFile(&descriptorpb.FileDescriptorProto{
		Name:   proto.String("planted.proto"),
		Syntax: proto.String("proto3"),
		MessageType: []*descriptorpb.DescriptorProto{
			{Name: proto.String("User"), Field: []*descriptorpb.FieldDescriptorProto{
				{Name: proto.String("password_hash"), Number: proto.Int32(1), Type: text},
			}},
			{Name: proto.String("Response"), Field: []*descriptorpb.FieldDescriptorProto{
				{Name: proto.String("user"), Number: proto.Int32(1), Type: message, TypeName: proto.String(".User")},
			}},
		},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if found := secretFields(f.Messages().ByName("Response"), nil); !slices.Equal(found, []string{"User.password_hash"}) {
		t.Errorf("planted violation: found %v", found)
	}
}
