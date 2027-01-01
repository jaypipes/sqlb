//
// Use and distribution licensed under the Apache license version 2.
//
// See the COPYING file in the root project directory for full text.
//

package grammar

// <subquery>    ::=   <left paren> <query expression> [ <order by clause> ] [ <limit clause> ] <right paren>

type Subquery struct {
	QueryExpression
	OrderBy *OrderByClause
	Limit   *LimitClause
}

// CursorSpecification returns the query and its clauses inside the parentheses.
func (q *Subquery) CursorSpecification() *CursorSpecification {
	return &CursorSpecification{Query: q.QueryExpression, OrderBy: q.OrderBy, Limit: q.Limit}
}

func (q *Subquery) ArgCount(count *int) {
	q.CursorSpecification().ArgCount(count)
}
