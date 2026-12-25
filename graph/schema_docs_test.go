package graph

import (
	"os"
	"strings"
	"testing"

	"github.com/vektah/gqlparser/v2"
	"github.com/vektah/gqlparser/v2/ast"
)

func loadSchema(t *testing.T) *ast.Schema {
	t.Helper()
	src, err := os.ReadFile("schema.graphqls")
	if err != nil {
		t.Fatal(err)
	}
	schema, gqlErr := gqlparser.LoadSchema(&ast.Source{Name: "schema.graphqls", Input: string(src)})
	if gqlErr != nil {
		t.Fatal(gqlErr)
	}
	return schema
}

// Every type, field and argument the API serves must say what it is: the
// schema descriptions are the API reference (introspection, the playground
// and docs/reference.md are all generated from them).
func TestEverySchemaElementIsDocumented(t *testing.T) {
	schema := loadSchema(t)
	for name, def := range schema.Types {
		if def.BuiltIn || strings.HasPrefix(name, "__") {
			continue
		}
		if strings.TrimSpace(def.Description) == "" {
			t.Errorf("type %s has no description", name)
		}
		for _, f := range def.Fields {
			if strings.HasPrefix(f.Name, "__") {
				continue
			}
			if strings.TrimSpace(f.Description) == "" {
				t.Errorf("field %s.%s has no description", name, f.Name)
			}
			for _, a := range f.Arguments {
				if strings.TrimSpace(a.Description) == "" {
					t.Errorf("argument %s.%s(%s) has no description", name, f.Name, a.Name)
				}
			}
		}
	}
}

func TestDeprecationsGiveAReplacementOrReason(t *testing.T) {
	schema := loadSchema(t)
	for name, def := range schema.Types {
		for _, f := range def.Fields {
			d := f.Directives.ForName("deprecated")
			if d == nil {
				continue
			}
			if reason := d.Arguments.ForName("reason"); reason == nil || strings.TrimSpace(reason.Value.Raw) == "" {
				t.Errorf("%s.%s is deprecated without a reason", name, f.Name)
			}
		}
	}
}
