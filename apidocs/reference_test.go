package apidocs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckedInReferenceIsCurrent(t *testing.T) {
	schema, err := Load(filepath.Join("..", SchemaPath))
	if err != nil {
		t.Fatal(err)
	}
	want := Render(schema)
	got, err := os.ReadFile(filepath.Join("..", ReferencePath))
	if err != nil {
		t.Fatalf("%v (run `go run ./cmd/gendocs`)", err)
	}
	if string(got) != want {
		t.Fatalf("%s is stale; run `go run ./cmd/gendocs` and commit the result", ReferencePath)
	}
}

func TestCheckedInOpenAPIIsCurrent(t *testing.T) {
	schema, err := Load(filepath.Join("..", SchemaPath))
	if err != nil {
		t.Fatal(err)
	}
	base, err := os.ReadFile(filepath.Join("..", OpenAPIBasePath))
	if err != nil {
		t.Fatal(err)
	}
	want, err := RenderOpenAPI(schema, string(base))
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join("..", OpenAPIPath))
	if err != nil || string(got) != want {
		t.Fatalf("%s is stale; run `go run ./cmd/gendocs` and commit the result", OpenAPIPath)
	}
}

func TestOpenAPIModelsMirrorTheSchema(t *testing.T) {
	schema, err := Load(filepath.Join("..", SchemaPath))
	if err != nil {
		t.Fatal(err)
	}
	base, err := os.ReadFile(filepath.Join("..", OpenAPIBasePath))
	if err != nil {
		t.Fatal(err)
	}
	out, err := RenderOpenAPI(schema, string(base))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"    Bot:\n      type: object\n",
		// Nullable object field.
		"        validation:\n          oneOf:\n            - $ref: '#/components/schemas/Validation'\n            - type: 'null'\n",
		// Non-null list of non-null objects.
		"        scorecards:\n          type: array\n          items:\n            $ref: '#/components/schemas/Scorecard'\n",
		// Nullable scalar argument noted on the query.
		"`before: Float` Return only bars",
		"          deprecated: true\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("openapi missing %q", want)
		}
	}
	if _, err := RenderOpenAPI(schema, "openapi: 3.1.0\n"); err == nil {
		t.Error("want an error for a base without the marker line")
	}
}

func TestRenderLinksOurTypesAndFlagsDeprecations(t *testing.T) {
	schema, err := Load(filepath.Join("..", SchemaPath))
	if err != nil {
		t.Fatal(err)
	}
	out := Render(schema)
	for _, want := range []string{
		`<a id="query-bot"></a>`,
		"[`Bot`](#type-bot)!",
		"[[`Scorecard`](#type-scorecard)!]!",
		"**Deprecated:** Retired DNN ensemble output; always 0.",
		"| [`crypto`](#query-crypto) | [`crypto`](#type-crypto)! | **Deprecated.**",
		"| [`setHolding`](#mutation-setholding) | [[`Holding`](#type-holding)!]! |",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("reference missing %q", want)
		}
	}
}
