// Package apidocs renders the GraphQL reference from the schema descriptions,
// so the written reference cannot drift from what the server serves.
package apidocs

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/vektah/gqlparser/v2"
	"github.com/vektah/gqlparser/v2/ast"
)

// SchemaPath and ReferencePath are relative to the module root.
const (
	SchemaPath    = "graph/schema.graphqls"
	ReferencePath = "docs/reference.md"
)

// Load parses the schema file at path.
func Load(path string) (*ast.Schema, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	schema, gqlErr := gqlparser.LoadSchema(&ast.Source{Name: path, Input: string(src)})
	if gqlErr != nil {
		return nil, gqlErr
	}
	return schema, nil
}

func anchor(kind, name string) string { return strings.ToLower(kind + "-" + name) }

// typeRef renders a type with a link when it is one of ours, e.g. [Bot](#type-bot)!.
func typeRef(schema *ast.Schema, t *ast.Type) string {
	if t.Elem != nil {
		s := "[" + typeRef(schema, t.Elem) + "]"
		if t.NonNull {
			s += "!"
		}
		return s
	}
	name := "`" + t.NamedType + "`"
	if def := schema.Types[t.NamedType]; def != nil && !def.BuiltIn {
		name = fmt.Sprintf("[`%s`](#%s)", t.NamedType, anchor("type", t.NamedType))
	}
	if t.NonNull {
		name += "!"
	}
	return name
}

// cell flattens a description into one Markdown table cell.
func cell(s string) string {
	s = strings.Join(strings.Fields(strings.ReplaceAll(s, "\n", " ")), " ")
	return strings.ReplaceAll(s, "|", "\\|")
}

func deprecation(f *ast.FieldDefinition) string {
	d := f.Directives.ForName("deprecated")
	if d == nil {
		return ""
	}
	reason := "No longer supported."
	if r := d.Arguments.ForName("reason"); r != nil {
		reason = r.Value.Raw
	}
	return "**Deprecated:** " + reason
}

func ourTypes(schema *ast.Schema) []*ast.Definition {
	var out []*ast.Definition
	for name, def := range schema.Types {
		if def.BuiltIn || strings.HasPrefix(name, "__") || def == schema.Query || def == schema.Mutation {
			continue
		}
		out = append(out, def)
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}

// operations writes the table and the sections of a root type's fields.
func operations(w func(string, ...any), schema *ast.Schema, title, kind string, root *ast.Definition) {
	w("## %s\n\n", title)
	w("| %s | Returns | Description |\n|---|---|---|\n", kind)
	for _, f := range root.Fields {
		if strings.HasPrefix(f.Name, "__") {
			continue
		}
		summary := strings.SplitN(strings.TrimSpace(f.Description), "\n\n", 2)[0]
		if deprecation(f) != "" {
			summary = "**Deprecated.** " + summary
		}
		w("| [`%s`](#%s) | %s | %s |\n", f.Name, anchor(kind, f.Name), typeRef(schema, f.Type), cell(summary))
	}
	w("\n")

	for _, f := range root.Fields {
		if strings.HasPrefix(f.Name, "__") {
			continue
		}
		w("<a id=\"%s\"></a>\n\n### `%s`\n\n", anchor(kind, f.Name), f.Name)
		if dep := deprecation(f); dep != "" {
			w("> %s\n\n", dep)
		}
		w("%s\n\n", strings.TrimSpace(f.Description))
		if len(f.Arguments) > 0 {
			w("**Arguments**\n\n| Name | Type | Description |\n|---|---|---|\n")
			for _, a := range f.Arguments {
				w("| `%s` | %s | %s |\n", a.Name, typeRef(schema, a.Type), cell(a.Description))
			}
			w("\n")
		}
		w("**Returns** %s\n\n", typeRef(schema, f.Type))
	}
}

// Render returns the Markdown reference for schema.
func Render(schema *ast.Schema) string {
	var b strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }

	w("# GraphQL reference\n\n")
	w("<!-- Generated from %s by `go run ./cmd/gendocs`. Do not edit by hand. -->\n\n", SchemaPath)
	w("Every query, mutation, type and field the Nexora API serves. For concepts, errors, limits and worked examples, ")
	w("see the [API guide](README.md).\n\n")

	operations(w, schema, "Queries", "Query", schema.Query)
	operations(w, schema, "Mutations", "Mutation", schema.Mutation)

	w("## Types\n\n")
	types := ourTypes(schema)
	names := make([]string, len(types))
	for i, def := range types {
		names[i] = fmt.Sprintf("[`%s`](#%s)", def.Name, anchor("type", def.Name))
	}
	w("%s\n\n", strings.Join(names, " · "))
	for _, def := range types {
		w("<a id=\"%s\"></a>\n\n### `%s`\n\n%s\n\n", anchor("type", def.Name), def.Name, strings.TrimSpace(def.Description))
		w("| Field | Type | Description |\n|---|---|---|\n")
		for _, f := range def.Fields {
			desc := cell(f.Description)
			if dep := deprecation(f); dep != "" {
				desc = cell(dep)
			}
			w("| `%s` | %s | %s |\n", f.Name, typeRef(schema, f.Type), desc)
		}
		w("\n")
	}
	return b.String()
}
