// Package api_test enforces the import rules of docs/harness/layer-structure.md.
package api_test

import (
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
	appErrors = "internal/apperror"
)

// allowed lists, per layer folder, the module folders it may import. Anything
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
	{layer: "internal", allowed: nil, thirdParty: true},
}

func layerOf(rel string) string { return strings.SplitN(filepath.ToSlash(rel), "/", 2)[0] }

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
		layer := layerOf(path)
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
		rel := strings.TrimPrefix(p, modulePath+"/")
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
	target := strings.Split(rel, "/")
	source := strings.Split(filepath.ToSlash(filepath.Dir(path)), "/")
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
		"admin imports admin":                {path: "service/admin/x.go", importPath: in("usecase/admin/input")},
		"admin imports a helper":             {path: "handler/grpc/admin/x.go", importPath: in("handler/grpc/helper")},
		"admin imports the domain":           {path: "service/admin/x.go", importPath: in("domain/model")},
		"the composition root imports admin": {path: "cmd/api/wire.go", importPath: in("service/admin")},
		"admin imports a shared usecase":     {path: "service/admin/x.go", importPath: in("usecase/input"), refused: true},
		"admin imports the shared handler":   {path: "handler/grpc/admin/x.go", importPath: in("handler/grpc"), refused: true},
		"shared code imports admin":          {path: "service/x.go", importPath: in("usecase/admin"), refused: true},
		"a shared helper imports admin":      {path: "service/helper/x.go", importPath: in("usecase/admin/output"), refused: true},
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
		"business layer imports infrastructure": {allowed: []string{"domain"}, importPath: modulePath + "/infrastructure/postgres"},
		"business layer imports third party":    {allowed: []string{"domain"}, importPath: "google.golang.org/grpc"},
		"business layer imports stubs":          {allowed: []string{"domain"}, importPath: stubPath + "/core/v1"},
		"application errors import a layer":     {thirdParty: true, importPath: modulePath + "/domain/model"},
		"domain imports application errors":     {allowed: []string{"domain"}, importPath: modulePath + "/" + appErrors},
		"handler imports service":               {allowed: handlerAllowed, thirdParty: true, stubs: true, importPath: modulePath + "/service"},
		"handler imports gateway":               {allowed: handlerAllowed, thirdParty: true, stubs: true, importPath: modulePath + "/domain/gateway"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := check(tc.allowed, tc.thirdParty, tc.stubs, tc.importPath); got == "" {
				t.Errorf("planted violation %s was not caught", tc.importPath)
			}
		})
	}
}
