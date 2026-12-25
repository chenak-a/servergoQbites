package graph

import (
	"context"

	"github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/errcode"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"github.com/vektah/gqlparser/v2/parser"
)

const (
	// maxSelections caps a document's fields and fragments once every fragment
	// is written out. The largest document in use is graphql-js's introspection
	// query, at 471. Validation compares same-named fields pairwise, so its
	// worst case grows with the square of this cap.
	maxSelections = 1_000
	// maxSelectionDepth leaves room for introspection, whose ofType chain
	// reaches 15 levels.
	maxSelectionDepth = 20
	// maxIntrospectionFields caps the __schema and __type fields of one
	// operation. The complexity limit does not price __schema at all.
	maxIntrospectionFields = 2
	// maxAliasLength bounds the response: an alias is repeated on every row of
	// a list, and the complexity limit ignores how long it is.
	maxAliasLength = 64

	errQueryTooLarge = "COMPLEXITY_LIMIT_EXCEEDED"
)

// QueryGuard rejects documents that are small to send but expensive to process:
// nested fragments that multiply when expanded, repeated introspection, and long
// aliases.
//
// It runs as a parameter mutator because gqlgen calls those before validation,
// and both validation and the complexity limit re-walk a fragment every time it
// is spread. Register it after AutomaticPersistedQuery, which fills in the query
// text. It visits each selection in the document once.
type QueryGuard struct{}

var _ interface {
	graphql.HandlerExtension
	graphql.OperationParameterMutator
} = QueryGuard{}

func (QueryGuard) ExtensionName() string { return "QueryGuard" }

func (QueryGuard) Validate(graphql.ExecutableSchema) error { return nil }

func (QueryGuard) MutateOperationParameters(_ context.Context, params *graphql.RawParams) *gqlerror.Error {
	doc, err := parser.ParseQuery(&ast.Source{Input: params.Query})
	if err != nil {
		return nil // The executor parses it again and reports the error.
	}
	return checkDocument(doc)
}

func checkDocument(doc *ast.QueryDocument) *gqlerror.Error {
	m := measurer{
		byName:   make(map[string]*ast.FragmentDefinition, len(doc.Fragments)),
		measured: make(map[*ast.FragmentDefinition]extent, len(doc.Fragments)),
	}
	for _, f := range doc.Fragments {
		if _, ok := m.byName[f.Name]; !ok {
			m.byName[f.Name] = f
		}
	}

	// Validation walks every definition on its own, used or not, so all count.
	var total extent
	introspection := 0
	for _, op := range doc.Operations {
		e := m.selectionSet(op.SelectionSet)
		total = total.plus(e)
		introspection = max(introspection, e.introspection)
	}
	for _, f := range doc.Fragments {
		total = total.plus(m.fragment(f))
	}

	switch {
	case m.cycle != "":
		err := gqlerror.Errorf("fragment %q spreads itself", m.cycle)
		errcode.Set(err, errcode.ValidationFailed)
		return err
	case total.selections > maxSelections:
		return tooLarge("query has more than %d selections with its fragments expanded", maxSelections)
	case total.depth > maxSelectionDepth:
		return tooLarge("query is nested more than %d levels deep", maxSelectionDepth)
	case m.longAlias:
		return tooLarge("query has an alias longer than %d characters", maxAliasLength)
	case introspection > maxIntrospectionFields:
		return tooLarge("operation has more than %d __schema or __type fields", maxIntrospectionFields)
	}
	return nil
}

func tooLarge(format string, limit int) *gqlerror.Error {
	err := gqlerror.Errorf(format, limit)
	errcode.Set(err, errQueryTooLarge)
	return err
}

// extent is the size of a selection set with its fragments expanded.
type extent struct {
	selections    int
	depth         int
	introspection int
}

// plus combines siblings. Counts stop just past their caps, so that doubling
// them at every level cannot overflow.
func (e extent) plus(o extent) extent {
	return extent{
		selections:    min(e.selections+o.selections, maxSelections+1),
		depth:         max(e.depth, o.depth),
		introspection: min(e.introspection+o.introspection, maxIntrospectionFields+1),
	}
}

// measurer computes extents, measuring each fragment once.
type measurer struct {
	byName    map[string]*ast.FragmentDefinition
	measured  map[*ast.FragmentDefinition]extent
	cycle     string
	longAlias bool
}

func (m *measurer) selectionSet(set ast.SelectionSet) extent {
	var total extent
	for _, selection := range set {
		one := extent{selections: 1}
		switch s := selection.(type) {
		case *ast.Field:
			one = one.plus(m.selectionSet(s.SelectionSet))
			one.depth++
			m.longAlias = m.longAlias || len(s.Alias) > maxAliasLength
			if s.Name == "__schema" || s.Name == "__type" {
				one = one.plus(extent{introspection: 1})
			}
		case *ast.InlineFragment:
			one = one.plus(m.selectionSet(s.SelectionSet))
		case *ast.FragmentSpread:
			if f := m.byName[s.Name]; f != nil {
				one = one.plus(m.fragment(f))
			}
		}
		total = total.plus(one)
	}
	return total
}

func (m *measurer) fragment(f *ast.FragmentDefinition) extent {
	if e, ok := m.measured[f]; ok {
		if e.selections < 0 && m.cycle == "" {
			m.cycle = f.Name
		}
		return e
	}
	m.measured[f] = extent{selections: -1} // In progress: meeting it again is a cycle.
	e := m.selectionSet(f.SelectionSet)
	m.measured[f] = e
	return e
}
