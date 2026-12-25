package apidocs

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/vektah/gqlparser/v2/ast"
)

// OpenAPI base (hand-written HTTP layer) and output (base + generated models),
// relative to the module root.
const (
	OpenAPIBasePath = "docs/openapi.base.yaml"
	OpenAPIPath     = "docs/openapi.yaml"
	// The base must end with this line, inside components.schemas.
	openAPIMarker = "    # GraphQL type schemas are appended below by `go run ./cmd/gendocs`."
)

var scalarJSONType = map[string]string{
	"Float": "number", "Int": "integer", "String": "string", "Boolean": "boolean", "ID": "string",
}

// quote renders s as a YAML double-quoted scalar (JSON string syntax is valid YAML).
func quote(s string) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	return strings.TrimSuffix(buf.String(), "\n")
}

// jsonSchema writes the JSON Schema of t at indent, without a description.
func jsonSchema(w func(string, ...any), schema *ast.Schema, t *ast.Type, indent string) {
	if t.Elem != nil {
		if t.NonNull {
			w("%stype: array\n", indent)
		} else {
			w("%stype: [array, 'null']\n", indent)
		}
		w("%sitems:\n", indent)
		jsonSchema(w, schema, t.Elem, indent+"  ")
		return
	}
	if js, ok := scalarJSONType[t.NamedType]; ok {
		if t.NonNull {
			w("%stype: %s\n", indent, js)
		} else {
			w("%stype: [%s, 'null']\n", indent, js)
		}
		return
	}
	ref := fmt.Sprintf("$ref: '#/components/schemas/%s'", t.NamedType)
	if t.NonNull {
		w("%s%s\n", indent, ref)
		return
	}
	w("%soneOf:\n%s  - %s\n%s  - type: 'null'\n", indent, indent, ref, indent)
}

func argumentsNote(schema *ast.Schema, f *ast.FieldDefinition) string {
	if len(f.Arguments) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n\nArguments:\n")
	for _, a := range f.Arguments {
		fmt.Fprintf(&b, "\n* `%s: %s` %s", a.Name, a.Type.String(), cell(a.Description))
	}
	return b.String()
}

// RenderOpenAPI appends a JSON Schema per GraphQL type (Query and Mutation
// included, so GraphQLResponse.data can reference them) to the hand-written base.
func RenderOpenAPI(schema *ast.Schema, base string) (string, error) {
	if !strings.HasSuffix(strings.TrimRight(base, "\n"), openAPIMarker) {
		return "", fmt.Errorf("%s must end with the line %q", OpenAPIBasePath, openAPIMarker)
	}
	var b strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
	w("# Generated from %s and %s by `go run ./cmd/gendocs`. Do not edit by hand.\n", OpenAPIBasePath, SchemaPath)
	w("%s\n", strings.TrimRight(base, "\n"))

	defs := append([]*ast.Definition{schema.Query, schema.Mutation}, ourTypes(schema)...)
	for _, def := range defs {
		w("    %s:\n      type: object\n", def.Name)
		w("      description: %s\n", quote(strings.TrimSpace(def.Description)))
		w("      properties:\n")
		for _, f := range def.Fields {
			if strings.HasPrefix(f.Name, "__") {
				continue
			}
			desc := strings.TrimSpace(f.Description)
			if def == schema.Query || def == schema.Mutation {
				desc += argumentsNote(schema, f)
			}
			w("        %s:\n", f.Name)
			jsonSchema(w, schema, f.Type, "          ")
			w("          description: %s\n", quote(desc))
			if dep := f.Directives.ForName("deprecated"); dep != nil {
				w("          deprecated: true\n")
			}
		}
	}
	return b.String(), nil
}

// WriteAll regenerates the Markdown reference and the OpenAPI document.
func WriteAll(root string) error {
	schema, err := Load(root + "/" + SchemaPath)
	if err != nil {
		return err
	}
	if err := os.WriteFile(root+"/"+ReferencePath, []byte(Render(schema)), 0o644); err != nil {
		return err
	}
	base, err := os.ReadFile(root + "/" + OpenAPIBasePath)
	if err != nil {
		return err
	}
	spec, err := RenderOpenAPI(schema, string(base))
	if err != nil {
		return err
	}
	return os.WriteFile(root+"/"+OpenAPIPath, []byte(spec), 0o644)
}
