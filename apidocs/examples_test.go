package apidocs

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/vektah/gqlparser/v2"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/validator/rules"
	"gopkg.in/yaml.v3"
)

func validate(t *testing.T, schema *ast.Schema, where, query string) {
	t.Helper()
	if _, errs := gqlparser.LoadQueryWithRules(schema, query, rules.NewDefaultRules()); len(errs) > 0 {
		t.Errorf("%s: example does not validate against the schema: %v\n%s", where, errs, query)
	}
}

// Every request example in the OpenAPI document must be a valid operation.
func TestOpenAPIRequestExamplesValidate(t *testing.T) {
	schema, err := Load(filepath.Join("..", SchemaPath))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join("..", OpenAPIBasePath))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Paths map[string]map[string]struct {
			RequestBody struct {
				Content map[string]struct {
					Examples map[string]struct {
						Value struct {
							Query string `yaml:"query"`
						} `yaml:"value"`
					} `yaml:"examples"`
				} `yaml:"content"`
			} `yaml:"requestBody"`
		} `yaml:"paths"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	examples := doc.Paths["/query"]["post"].RequestBody.Content["application/json"].Examples
	if len(examples) < 5 {
		t.Fatalf("want the request examples, found %d", len(examples))
	}
	for name, ex := range examples {
		validate(t, schema, "openapi example "+name, ex.Value.Query)
	}
}

var graphqlBlock = regexp.MustCompile("(?s)```graphql\n(.*?)```")

// Every ```graphql block in the guide must be a valid operation.
func TestGuideExamplesValidate(t *testing.T) {
	schema, err := Load(filepath.Join("..", SchemaPath))
	if err != nil {
		t.Fatal(err)
	}
	guide, err := os.ReadFile(filepath.Join("..", "docs", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	blocks := graphqlBlock.FindAllStringSubmatch(string(guide), -1)
	if len(blocks) < 3 {
		t.Fatalf("want the guide's GraphQL examples, found %d", len(blocks))
	}
	for i, b := range blocks {
		validate(t, schema, "guide block "+string(rune('1'+i)), b[1])
	}
}
