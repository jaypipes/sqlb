//
// Use and distribution licensed under the Apache license version 2.
//
// See the COPYING file in the root project directory for full text.
//

package expr

import (
	"fmt"

	"github.com/jaypipes/sqlb/core/grammar"
	"github.com/jaypipes/sqlb/core/types"
	"github.com/jaypipes/sqlb/internal/inspect"
)

// Scalar projects the selection as a parenthesized expression in the SELECT
// list. Passing the selection directly to Select still creates a derived table
// in FROM. The caller must ensure the subquery returns at most one row.
//
// Scalar panics if the selection does not project exactly one column. Use
// ScalarE to handle the error instead.
func (s *Selection) Scalar() types.Projection {
	p, err := s.ScalarE()
	if err != nil {
		panic(err)
	}
	return p
}

// ScalarE is like Scalar but returns an error for an invalid select list.
func (s *Selection) ScalarE() (types.Projection, error) {
	if s == nil || s.qs == nil {
		return nil, fmt.Errorf("cannot call Scalar before Selection has a query specification")
	}
	// Count can replace the select list without changing the original columns.
	list := s.qs.SelectList
	if list.Asterisk || len(list.Sublists) != 1 ||
		list.Sublists[0].Asterisk || list.Sublists[0].DerivedColumn == nil {
		return nil, fmt.Errorf("a scalar subquery must select exactly one column")
	}
	return scalarProjection{value: *inspect.ValueExpressionFromAny(s.Query())}, nil
}

type scalarProjection struct {
	value grammar.ValueExpression
	alias string
}

func (p scalarProjection) Name() string {
	return p.alias
}

// The inner FROM clause does not contribute tables to the outer query.
func (p scalarProjection) References() types.Relation {
	return nil
}

func (p scalarProjection) As(alias string) types.Projection {
	p.alias = alias
	return p
}

func (p scalarProjection) DerivedColumn() *grammar.DerivedColumn {
	dc := &grammar.DerivedColumn{Value: p.value}
	if p.alias != "" {
		dc.As = &p.alias
	}
	return dc
}

func (p scalarProjection) Asc() grammar.SortSpecification {
	key := p.value
	if p.alias != "" {
		key = *inspect.ValueExpressionFromAny(&grammar.ColumnReference{
			BasicIdentifierChain: &grammar.IdentifierChain{Identifiers: []string{p.alias}},
		})
	}
	return grammar.SortSpecification{Key: key}
}

func (p scalarProjection) Desc() grammar.SortSpecification {
	spec := p.Asc()
	spec.Order = grammar.OrderSpecificationDesc
	return spec
}
