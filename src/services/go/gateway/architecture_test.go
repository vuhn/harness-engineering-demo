// Package gateway_test enforces the edge proxy rules of docs/harness/layer-structure.md.
package gateway_test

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
	repoPath   = "github.com/vuhn/harness-engineering-demo"
	modulePath = repoPath + "/gateway"
	stubPath   = repoPath + "/proto/go"
)

// violation returns why a source file at path may not import p, or "".
func violation(path, p string) string {
	layer := strings.SplitN(filepath.ToSlash(path), "/", 2)[0]
	source := strings.Split(filepath.ToSlash(filepath.Dir(path)), "/")
	rel, ours := strings.CutPrefix(p, modulePath+"/")
	target := strings.Split(rel, "/")
	switch {
	case ours && slices.Contains(source, "admin") && !slices.Contains(target, "admin") && !slices.Contains(target, "helper"):
		return "admin code imports only admin/ and helper/ packages"
	case ours && slices.Contains(target, "admin") && !slices.Contains(source, "admin") && layer != "cmd":
		return "only the composition root imports admin/"
	case layer != "handler" && layer != "cmd":
		return "an edge proxy has only handler/ and cmd/"
	case !strings.HasPrefix(p, repoPath+"/"), strings.HasPrefix(p, stubPath+"/"):
		return ""
	case strings.HasPrefix(p, modulePath+"/handler/"):
		return ""
	}
	return "only its own handler packages and the shared stubs"
}

func TestImports(t *testing.T) {
	files := 0
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		files++
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range f.Imports {
			p := strings.Trim(imp.Path.Value, `"`)
			if msg := violation(path, p); msg != "" {
				t.Errorf("%s imports %s: %s", path, p, msg)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if files == 0 {
		t.Error("no source files: the check would pass vacuously")
	}
}

func TestViolationRejects(t *testing.T) {
	type violationCase struct {
		path       string
		importPath string
	}

	tests := map[string]violationCase{
		"a business layer":         {path: "service/x.go", importPath: "context"},
		"the api service":          {path: "handler/http/x.go", importPath: repoPath + "/api/domain/model"},
		"handler imports the cmd":  {path: "handler/http/x.go", importPath: modulePath + "/cmd/gateway"},
		"the router imports admin": {path: "handler/http/router.go", importPath: modulePath + "/handler/http/admin"},
		"admin imports the router": {path: "handler/http/admin/x.go", importPath: modulePath + "/handler/http"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if violation(tc.path, tc.importPath) == "" {
				t.Errorf("planted violation %s -> %s was not caught", tc.path, tc.importPath)
			}
		})
	}
}
