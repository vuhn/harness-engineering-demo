// Package api_test enforces the import rules of docs/harness/layer-structure.md.
package api_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	modulePath = "github.com/vuhn/harness-engineering-demo/api"
	stubPath   = "github.com/vuhn/harness-engineering-demo/proto/go"
	// appErrors is the one package outside the layers that they share.
	appErrors = "apperror"
)

// allowed lists, per layer folder, the module folders it may import. Folders are
// relative to the source root (internal/); cmd/ is beside it. Anything
// outside the module must be the standard library, except where thirdParty is true.
var rules = []struct {
	layer      string
	allowed    []string
	thirdParty bool
	stubs      bool
}{
	{layer: "domain", allowed: []string{"domain"}},
	{layer: "usecase", allowed: []string{"domain", "usecase"}},
	{layer: "service", allowed: []string{"domain", "usecase", "service", appErrors}},
	{layer: "infrastructure", allowed: []string{"domain", "infrastructure", appErrors}, thirdParty: true},
	{layer: "handler", allowed: []string{"domain/model", "usecase", "handler", appErrors}, thirdParty: true, stubs: true},
	{layer: "cmd", allowed: []string{"domain", "usecase", "service", "infrastructure", "handler", "cmd", appErrors}, thirdParty: true, stubs: true},
	// the shared application errors import no layer of the service
	{layer: appErrors, allowed: nil, thirdParty: true},
}

// sourcePath is rel without the source root, internal/. Code belongs there or in
// cmd/; anything else is false.
func sourcePath(rel string) (string, bool) {
	rel = filepath.ToSlash(rel)
	if inner, ok := strings.CutPrefix(rel, "internal/"); ok {
		return inner, true
	}
	return rel, rel == "cmd" || strings.HasPrefix(rel, "cmd/")
}

func TestLayerImports(t *testing.T) {
	seen := map[string]bool{}
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "mocks" {
			return fs.SkipDir // generated gomock test doubles, only imported by tests
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		source, ok := sourcePath(path)
		if !ok {
			t.Errorf("%s: code is kept in internal/ or cmd/", path)
			return nil
		}
		layer, _, _ := strings.Cut(source, "/")
		for _, r := range rules {
			if r.layer != layer {
				continue
			}
			seen[layer] = true
			f, perr := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if perr != nil {
				return perr
			}
			for _, imp := range f.Imports {
				p := strings.Trim(imp.Path.Value, `"`)
				if msg := check(r.allowed, r.thirdParty, r.stubs, p); msg != "" {
					t.Errorf("%s imports %s: %s", path, p, msg)
				}
				if msg := adminViolation(path, p); msg != "" {
					t.Errorf("%s imports %s: %s", path, p, msg)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rules {
		if !seen[r.layer] {
			t.Errorf("layer %q has no source files: the check would pass vacuously", r.layer)
		}
	}
}

func check(allowed []string, thirdParty, stubs bool, p string) string {
	switch {
	case strings.HasPrefix(p, stubPath):
		if !stubs {
			return "generated stubs only in handler and the composition root"
		}
	case strings.HasPrefix(p, modulePath+"/"):
		rel, ok := sourcePath(strings.TrimPrefix(p, modulePath+"/"))
		if !ok {
			return "module packages are in internal/ or cmd/"
		}
		for _, a := range allowed {
			if rel == a || strings.HasPrefix(rel, a+"/") {
				return ""
			}
		}
		return "layer dependency points the wrong way"
	case !strings.Contains(strings.SplitN(p, "/", 2)[0], "."):
		// standard library
	case !thirdParty:
		return "third-party package in the business layer"
	}
	return ""
}

// adminViolation returns why the source file at path may not import p under the
// audience rule of layer-structure.md "Separating an audience", or "".
func adminViolation(path, p string) string {
	rel, ours := strings.CutPrefix(p, modulePath+"/")
	if !ours {
		return ""
	}
	rel, _ = sourcePath(rel)
	target := strings.Split(rel, "/")
	dir, _ := sourcePath(filepath.Dir(path))
	source := strings.Split(dir, "/")
	switch {
	case slices.Contains(source, "admin"):
		delivery := target[0] == "handler" || target[0] == "usecase" || target[0] == "service"
		if delivery && !slices.Contains(target, "admin") && !slices.Contains(target, "helper") {
			return "admin code imports only admin/ and helper/ packages of handler, usecase and service"
		}
	case slices.Contains(target, "admin") && source[0] != "cmd":
		return "only admin code and the composition root import admin/"
	}
	return ""
}

func TestAdminRule(t *testing.T) {
	type adminCase struct {
		path       string
		importPath string
		refused    bool
	}
	in := func(p string) string { return modulePath + "/" + p }
	tests := map[string]adminCase{
		"admin imports admin":                {path: "internal/service/admin/x.go", importPath: in("internal/usecase/admin/input")},
		"admin imports a helper":             {path: "internal/handler/grpc/admin/x.go", importPath: in("internal/handler/grpc/helper")},
		"admin imports the domain":           {path: "internal/service/admin/x.go", importPath: in("internal/domain/model")},
		"the composition root imports admin": {path: "cmd/api/wire.go", importPath: in("internal/service/admin")},
		"admin imports a shared usecase":     {path: "internal/service/admin/x.go", importPath: in("internal/usecase/input"), refused: true},
		"admin imports the shared handler":   {path: "internal/handler/grpc/admin/x.go", importPath: in("internal/handler/grpc"), refused: true},
		"shared code imports admin":          {path: "internal/service/x.go", importPath: in("internal/usecase/admin"), refused: true},
		"a shared helper imports admin":      {path: "internal/service/helper/x.go", importPath: in("internal/usecase/admin/output"), refused: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if msg := adminViolation(tc.path, tc.importPath); (msg != "") != tc.refused {
				t.Errorf("%s -> %s: %q", tc.path, tc.importPath, msg)
			}
		})
	}
}

func TestCheckRejectsViolations(t *testing.T) {
	type violationCase struct {
		allowed    []string
		thirdParty bool
		stubs      bool
		importPath string
	}

	handlerAllowed := []string{"domain/model", "usecase", "handler"}
	tests := map[string]violationCase{
		"business layer imports infrastructure": {allowed: []string{"domain"}, importPath: modulePath + "/internal/infrastructure/postgres"},
		"business layer imports third party":    {allowed: []string{"domain"}, importPath: "google.golang.org/grpc"},
		"business layer imports stubs":          {allowed: []string{"domain"}, importPath: stubPath + "/core/v1"},
		"application errors import a layer":     {thirdParty: true, importPath: modulePath + "/internal/domain/model"},
		"domain imports application errors":     {allowed: []string{"domain"}, importPath: modulePath + "/internal/" + appErrors},
		"handler imports service":               {allowed: handlerAllowed, thirdParty: true, stubs: true, importPath: modulePath + "/internal/service"},
		"handler imports gateway":               {allowed: handlerAllowed, thirdParty: true, stubs: true, importPath: modulePath + "/internal/domain/gateway"},
		"a layer outside internal/":             {allowed: []string{"domain"}, importPath: modulePath + "/domain/model"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := check(tc.allowed, tc.thirdParty, tc.stubs, tc.importPath); got == "" {
				t.Errorf("planted violation %s was not caught", tc.importPath)
			}
		})
	}
}

// bareErrors returns where a file returns an error it made itself that is not an
// application error (layer-structure.md rule 14). It cannot see a dependency's
// error returned as it is; review does (layer-checklist.md item 16).
func bareErrors(files *token.FileSet, f *ast.File) []string {
	var found []string
	ast.Inspect(f, func(n ast.Node) bool {
		ret, ok := n.(*ast.ReturnStmt)
		if !ok {
			return true
		}
		for _, result := range ret.Results {
			call, ok := result.(*ast.CallExpr)
			if !ok {
				continue
			}
			selector, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				continue
			}
			if pkg, ok := selector.X.(*ast.Ident); ok {
				switch pkg.Name + "." + selector.Sel.Name {
				case "fmt.Errorf", "errors.New":
					found = append(found, files.Position(call.Pos()).String())
				}
			}
		}
		return true
	})
	return found
}

func TestServiceAndHandlerReturnApplicationErrors(t *testing.T) {
	for _, root := range []string{"internal/service", "internal/handler"} {
		seen := false
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() && d.Name() == "mocks" {
				return fs.SkipDir
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			seen = true
			files := token.NewFileSet()
			f, perr := parser.ParseFile(files, path, nil, 0)
			if perr != nil {
				return perr
			}
			for _, at := range bareErrors(files, f) {
				t.Errorf("%s: return an apperror, with this as its cause", at)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if !seen {
			t.Errorf("%s has no source files: the check would pass vacuously", root)
		}
	}
}

func TestBareErrorRule(t *testing.T) {
	type bareCase struct {
		result string
		found  int
	}
	tests := map[string]bareCase{
		"a wrapped error":             {result: `fmt.Errorf("find: %w", err)`, found: 1},
		"a new error":                 {result: `errors.New("down")`, found: 1},
		"an application error":        {result: `apperror.ErrUnavailable.WithCause(fmt.Errorf("find: %w", err))`},
		"an error passed on as it is": {result: `err`},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			files := token.NewFileSet()
			f, err := parser.ParseFile(files, "x.go", "package x\nfunc f() error { return "+tc.result+" }", 0)
			if err != nil {
				t.Fatal(err)
			}
			if got := bareErrors(files, f); len(got) != tc.found {
				t.Errorf("%s: found %v, want %d", tc.result, got, tc.found)
			}
		})
	}
}

// misplacedHelpers returns the functions of one service package that break
// layer-structure.md rule 15: a helper of one service is a private method of it,
// and a helper of several is in a file that holds no service.
func misplacedHelpers(files map[string]*ast.File) []string {
	services := map[string]bool{} // the files with a method
	for path, f := range files {
		for _, decl := range f.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv != nil {
				services[path] = true
			}
		}
	}
	var found []string
	for path, f := range files {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Name.IsExported() {
				continue
			}
			var users []string
			for other, o := range files {
				uses := 0
				ast.Inspect(o, func(n ast.Node) bool {
					if name, ok := n.(*ast.Ident); ok && name.Name == fn.Name.Name && name != fn.Name {
						uses++
					}
					return true
				})
				if uses > 0 {
					users = append(users, other)
				}
			}
			switch {
			case services[path]:
				found = append(found, path+": "+fn.Name.Name+" is in the file of a service: make it a private method, or move it to a file of its own when several services use it")
			case len(users) == 1 && services[users[0]]:
				found = append(found, path+": "+fn.Name.Name+" is used only by "+users[0]+": make it a private method there")
			}
		}
	}
	slices.Sort(found)
	return found
}

func TestServiceHelpersAreInTheirPlace(t *testing.T) {
	packages := map[string]map[string]*ast.File{}
	err := filepath.WalkDir("internal/service", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, perr := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if perr != nil {
			return perr
		}
		dir := filepath.Dir(path)
		if packages[dir] == nil {
			packages[dir] = map[string]*ast.File{}
		}
		packages[dir][path] = f
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(packages) == 0 {
		t.Error("internal/service has no source files: the check would pass vacuously")
	}
	for _, files := range packages {
		for _, msg := range misplacedHelpers(files) {
			t.Error(msg)
		}
	}
}

func TestMisplacedHelperRule(t *testing.T) {
	type helperCase struct {
		creator string
		mover   string
		shared  string
		found   int
	}
	const (
		creator = "type C struct{}\nfunc (c *C) Create() { check() }\n"
		mover   = "type M struct{}\nfunc (m *M) Move() { check() }\n"
		idle    = "type M struct{}\nfunc (m *M) Move() {}\n"
		check   = "func check() {}\n"
	)
	tests := map[string]helperCase{
		"a private method":                      {creator: "type C struct{}\nfunc (c *C) Create() { c.check() }\nfunc (c *C) check() {}\n", mover: idle},
		"shared, in a file of its own":          {creator: creator, mover: mover, shared: check},
		"a helper of a shared function":         {creator: creator, mover: mover, shared: check + "func other() { check() }\n"},
		"a constructor":                         {creator: "type C struct{}\nfunc NewC() *C { return &C{} }\nfunc (c *C) Create() {}\n", mover: idle},
		"of one service, a package function":    {creator: creator + check, mover: idle, found: 1},
		"shared, in the file of one of them":    {creator: creator + check, mover: mover, found: 1},
		"in a file of its own, for one service": {creator: creator, mover: idle, shared: check, found: 1},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			files := map[string]*ast.File{}
			for path, source := range map[string]string{"creator.go": tc.creator, "mover.go": tc.mover, "shared.go": tc.shared} {
				f, err := parser.ParseFile(token.NewFileSet(), path, "package x\n"+source, 0)
				if err != nil {
					t.Fatal(err)
				}
				files[path] = f
			}
			if got := misplacedHelpers(files); len(got) != tc.found {
				t.Errorf("found %q, want %d", got, tc.found)
			}
		})
	}
}

// callerRule limits which files may use names that tell who the caller is
// without checking a permission (docs/permissions-list.md "Own tenants"). It sees
// names only: an operation that calls no authorizer at all is for the reviewer.
type callerRule struct {
	names []string
	roots []string
	users []string // the only files allowed. Do not add an operation: it calls an authorizer
}

var callerRules = map[string]callerRule{
	"only ListMyTenants may identify the caller without a permission": {
		names: []string{"CallerIdentifier", "Identify"},
		roots: []string{"internal", "cmd"},
		users: []string{
			"internal/usecase/helper/caller_identifier.go",
			"internal/service/helper/caller_identifier.go",
			"internal/service/helper/tenant_authorizer.go",
			"internal/service/my_tenant_lister.go",
		},
	},
	"only the authorizers and the caller identifier may verify a token": {
		names: []string{"TokenVerifier", "VerifyToken"},
		roots: []string{"internal/usecase", "internal/service", "internal/handler"},
		users: []string{
			"internal/service/helper/authorizer.go",
			"internal/service/helper/caller_identifier.go",
		},
	},
}

// usesOf returns where f uses one of the names, by whatever type.
func usesOf(files *token.FileSet, f *ast.File, names []string) []string {
	var found []string
	ast.Inspect(f, func(n ast.Node) bool {
		if name, ok := n.(*ast.Ident); ok && slices.Contains(names, name.Name) {
			found = append(found, files.Position(name.Pos()).String())
		}
		return true
	})
	return found
}

func TestOnlyOwnTenantsSkipsThePermission(t *testing.T) {
	for reason, rule := range callerRules {
		t.Run(reason, func(t *testing.T) {
			users := map[string]bool{}
			for _, root := range rule.roots {
				err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
					if err != nil {
						return err
					}
					if d.IsDir() && d.Name() == "mocks" {
						return fs.SkipDir
					}
					if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
						return nil
					}
					files := token.NewFileSet()
					f, perr := parser.ParseFile(files, path, nil, 0)
					if perr != nil {
						return perr
					}
					at := usesOf(files, f, rule.names)
					if len(at) == 0 {
						return nil
					}
					path = filepath.ToSlash(path)
					users[path] = true
					if !slices.Contains(rule.users, path) {
						t.Errorf("%s: %s", at[0], reason)
					}
					return nil
				})
				if err != nil {
					t.Fatal(err)
				}
			}
			for _, path := range rule.users {
				if !users[path] {
					t.Errorf("%s does not use it: the check would pass vacuously", path)
				}
			}
		})
	}
}

func TestUncheckedCallerRule(t *testing.T) {
	type callerCase struct {
		source string
		found  int // over all rules
	}
	tests := map[string]callerCase{
		"holds the interface":              {source: "type s struct { callers helper.CallerIdentifier }", found: 1},
		"calls it by its own type":         {source: "func f(c caller) { c.Identify(nil, `t`) }", found: 1},
		"holds the token verifier":         {source: "type s struct { tokens gateway.TokenVerifier }", found: 1},
		"verifies a token by its own type": {source: "func f(v verifier) { v.VerifyToken(nil, `t`) }", found: 1},
		"calls an authorizer instead":      {source: "func f(a helper.TenantAuthorizer) { a.AuthorizeTenant(nil, `t`, `id`, key) }"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			files := token.NewFileSet()
			f, err := parser.ParseFile(files, "x.go", "package x\n"+tc.source, 0)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, rule := range callerRules {
				got = append(got, usesOf(files, f, rule.names)...)
			}
			if len(got) != tc.found {
				t.Errorf("%s: found %v, want %d", tc.source, got, tc.found)
			}
		})
	}
}
