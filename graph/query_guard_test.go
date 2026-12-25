package graph

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/99designs/gqlgen/graphql/introspection"
	"github.com/chenak/hackernews/graph/generated"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"github.com/vektah/gqlparser/v2/parser"
)

// graphqlJSIntrospection is getIntrospectionQuery() of graphql-js 16.15, which
// GraphiQL and the playground send. Its ofType chain is deeper than gqlgen's.
const graphqlJSIntrospection = `
query IntrospectionQuery {
	__schema {
		queryType { name kind }
		mutationType { name kind }
		subscriptionType { name kind }
		types {
			...FullType
		}
		directives {
			name
			description
			locations
			args {
				...InputValue
			}
		}
	}
}
fragment FullType on __Type {
	kind
	name
	description
	fields(includeDeprecated: true) {
		name
		description
		args {
			...InputValue
		}
		type {
			...TypeRef
		}
		isDeprecated
		deprecationReason
	}
	inputFields {
		...InputValue
	}
	interfaces {
		...TypeRef
	}
	enumValues(includeDeprecated: true) {
		name
		description
		isDeprecated
		deprecationReason
	}
	possibleTypes {
		...TypeRef
	}
}
fragment InputValue on __InputValue {
	name
	description
	type { ...TypeRef }
	defaultValue
}
fragment TypeRef on __Type {
	kind
	name
	ofType {
		name
		kind
		ofType {
			name
			kind
			ofType {
				name
				kind
				ofType {
					name
					kind
					ofType {
						name
						kind
						ofType {
							name
							kind
							ofType {
								name
								kind
								ofType {
									name
									kind
									ofType {
										name
										kind
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
`

// doubling returns fragments that each spread the next one twice, so that the
// first expands to 2^levels copies of leaf.
func doubling(levels int, on, leaf string) string {
	var b strings.Builder
	for i := range levels {
		fmt.Fprintf(&b, " fragment F%d on %s { ...F%d ...F%d }", i, on, i+1, i+1)
	}
	fmt.Fprintf(&b, " fragment F%d on %s { %s }", levels, on, leaf)
	return b.String()
}

func guard(t *testing.T, query string) *gqlerror.Error {
	t.Helper()
	doc, err := parser.ParseQuery(&ast.Source{Input: query})
	if err != nil {
		t.Fatal(err)
	}
	return checkDocument(doc)
}

func TestQueryGuardAccepts(t *testing.T) {
	schema := generated.NewExecutableSchema(NewConfig(nil)).Schema()
	for name, query := range map[string]string{
		"gqlgen introspection":      introspection.Query,
		"graphql-js introspection":  graphqlJSIntrospection,
		"ui candles":                uiCandles,
		"ui signals":                uiSignals,
		"ui holdings":               uiHoldings,
		"ui import trades":          uiImportTrades,
		"ui meta":                   uiMeta,
		"ui quote":                  uiQuote,
		"ui symbols":                uiSymbols,
		"every candle field":        `{ candles(name: "X", limit: 5000) ` + everyField(schema, "CandlePage") + "}",
		"every bot field":           `{ bot(name: "X") ` + everyField(schema, "Bot") + "}",
		"longest alias":             "{ " + strings.Repeat("a", maxAliasLength) + ": __typename }",
		"schema and one type":       `{ __schema { description } __type(name: "Bot") { name } }`,
		"one fragment spread often": "{" + aliased(50, `cryptoMeta(name: "X") { ...M }`) + "} fragment M on CryptoMeta { name time }",
	} {
		t.Run(name, func(t *testing.T) {
			if err := guard(t, query); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestQueryGuardRejects(t *testing.T) {
	const tooLarge, invalid = errQueryTooLarge, "GRAPHQL_VALIDATION_FAILED"
	nested := "description"
	for range maxSelectionDepth {
		nested = "ofType { " + nested + " }"
	}
	for _, tt := range []struct {
		name, query, code string
	}{
		{"nested fragments", "{ ...F0 }" + doubling(40, "Query", "__typename"), tooLarge},
		{"enough levels to overflow a count", "{ ...F0 }" + doubling(500, "Query", "__typename"), tooLarge},
		{"nested fragments nobody spreads", "{ __typename }" + doubling(40, "Query", "__typename"), tooLarge},
		{"nested fragments in an operation not run", "query A { __typename } query B { ...F0 }" + doubling(40, "Query", "__typename"), tooLarge},
		{"repeated field", "{" + strings.Repeat(" __typename", maxSelections+1) + "}", tooLarge},
		{"deep nesting", `{ __type(name: "Bot") { ` + nested + " } }", tooLarge},
		{"400 aliased __schema", "{" + aliased(400, "__schema { description }") + "}", tooLarge},
		{"aliased __type", "{" + aliased(3, `__type(name: "Bot") { name }`) + "}", tooLarge},
		{"__schema repeated by a fragment", "{ ...F0 }" + doubling(2, "Query", "__schema { description }"), tooLarge},
		{"__schema in inline fragments", "{" + strings.Repeat(" ... { __schema { description } }", 3) + "}", tooLarge},
		{"long alias on every row", `{ candles(name: "X", limit: 5000) { data { hcl { ` + strings.Repeat("a", maxAliasLength+1) + ": Close } } } }", tooLarge},
		{"fragment cycle", "{ ...A } fragment A on Query { ...B } fragment B on Query { ...A }", invalid},
	} {
		t.Run(tt.name, func(t *testing.T) {
			start := time.Now()
			err := guard(t, tt.query)
			if err == nil || err.Extensions["code"] != tt.code {
				t.Fatalf("err = %v, want code %s", err, tt.code)
			}
			// Expanding 40 levels takes hours; the margin is for slow CI machines.
			if took := time.Since(start); took > time.Second {
				t.Errorf("took %v", took)
			}
		})
	}
}
