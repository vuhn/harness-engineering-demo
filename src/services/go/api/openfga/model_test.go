// Tests of model.fga: its keys against the permission list, and, against a real
// OpenFGA, who it lets do what (make live-test).
package openfga_test

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	openfgav1 "github.com/openfga/api/proto/openfga/v1"
	"github.com/openfga/language/pkg/go/transformer"
)

const (
	modelFile       = "model.fga"
	permissionsFile = "../../../../../docs/permissions-list.md"
)

// listedKeys returns the keys the permission list checks on the object type.
func listedKeys(t *testing.T, objectType string) []string {
	t.Helper()
	list, err := os.ReadFile(permissionsFile)
	if err != nil {
		t.Fatal(err)
	}
	row := regexp.MustCompile("(?m)^\\| `((?:platform|tenant)\\.[a-z_.]+)` \\| `" + objectType + "`")
	var keys []string
	for _, m := range row.FindAllStringSubmatch(string(list), -1) {
		keys = append(keys, m[1])
	}
	slices.Sort(keys)
	return keys
}

func TestModelHoldsTheListedKeys(t *testing.T) {
	type typeCase struct {
		wantCount int
	}
	tests := map[string]typeCase{
		"platform": {wantCount: 19},
		"tenant":   {wantCount: 13},
		"folder":   {wantCount: 6},
		"document": {wantCount: 7},
	}

	dsl, err := os.ReadFile(modelFile)
	if err != nil {
		t.Fatal(err)
	}
	model, err := transformer.TransformDSLToProto(string(dsl))
	if err != nil {
		t.Fatal(err)
	}
	for objectType, tc := range tests {
		t.Run(objectType, func(t *testing.T) {
			i := slices.IndexFunc(model.GetTypeDefinitions(), func(d *openfgav1.TypeDefinition) bool { return d.GetType() == objectType })
			if i < 0 {
				t.Fatalf("no type %s", objectType)
			}
			var got []string
			for relation := range model.GetTypeDefinitions()[i].GetRelations() {
				if !strings.Contains(relation, ".") {
					continue
				}
				got = append(got, relation)
				// a key is computed from roles and switches: no tuple can grant it
				meta := model.GetTypeDefinitions()[i].GetMetadata().GetRelations()[relation]
				if n := len(meta.GetDirectlyRelatedUserTypes()); n != 0 {
					t.Errorf("%s can be granted directly", relation)
				}
			}
			slices.Sort(got)
			want := listedKeys(t, objectType)
			if len(want) != tc.wantCount {
				t.Errorf("the list has %d %s keys, want %d", len(want), objectType, tc.wantCount)
			}
			if !slices.Equal(got, want) {
				t.Errorf("model keys = %v\nlisted keys = %v", got, want)
			}
		})
	}
}
