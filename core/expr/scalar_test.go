//
// Use and distribution licensed under the Apache license version 2.
//
// See the COPYING file in the root project directory for full text.
//

package expr_test

import (
	"testing"

	"github.com/jaypipes/sqlb/core/expr"
	"github.com/jaypipes/sqlb/core/types"
	"github.com/jaypipes/sqlb/internal/builder"
	"github.com/jaypipes/sqlb/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestScalarSelection(t *testing.T) {
	m := testutil.M()
	users, articles := m.T("users"), m.T("articles")
	count := expr.Select(articles.Count()).
		Where(expr.Equal(articles.C("author"), users.C("id")))
	scalar := count.Scalar()
	named := scalar.As("article_count")

	q := expr.Select(users.C("id"), users.C("name"), named)
	sql, args := builder.New().StringArgs(q.Query())
	assert.Equal(t, "SELECT users.id, users.name, (SELECT COUNT(*) FROM articles WHERE articles.author = users.id) AS article_count FROM users", sql)
	assert.Empty(t, args)
	assert.Equal(t, named, q.C("article_count"))
	assert.Empty(t, scalar.Name())

	// A bare selection must still mean a derived table in FROM.
	ids := expr.Select(articles.C("id"))
	outer := expr.Select(users.C("id"), ids.Scalar())
	sql, _ = builder.New().StringArgs(outer.Query())
	assert.Equal(t, "SELECT users.id, (SELECT articles.id FROM articles) FROM users", sql)
	sql, _ = builder.New().StringArgs(expr.Select(ids).Query())
	assert.Equal(t, "SELECT derived0.id FROM (SELECT articles.id FROM articles) AS derived0", sql)
}

func TestScalarSelectionArguments(t *testing.T) {
	m := testutil.M()
	users, articles := m.T("users"), m.T("articles")
	latest := expr.Select(articles.C("id")).
		Where(expr.Equal(articles.C("state"), "published")).
		OrderBy(articles.C("id").Desc()).
		LimitWithOffset(1, 2).Scalar().As("latest")
	q := expr.Select(users.C("id"), latest).
		Where(expr.Equal(users.C("name"), "Ada")).
		OrderBy(latest.Desc())
	b := builder.New(types.WithDialect(types.DialectPostgreSQL))
	sql, args := b.StringArgs(q.Query())
	assert.Equal(t, "SELECT users.id, (SELECT articles.id FROM articles WHERE articles.state = $1 ORDER BY articles.id DESC LIMIT $2 OFFSET $3) AS latest FROM users WHERE users.name = $4 ORDER BY latest DESC", sql)
	assert.Equal(t, []interface{}{"published", 1, 2, "Ada"}, args)
}

func TestScalarSelectionWidth(t *testing.T) {
	users := testutil.M().T("users")
	for _, q := range []*expr.Selection{nil, {}, expr.Select(users.C("id"), users.C("name"))} {
		p, err := q.ScalarE()
		assert.Error(t, err)
		assert.Nil(t, p)
		assert.Panics(t, func() { q.Scalar() })
	}

	// Count replaces the SELECT list even if the original table has many columns.
	p, err := expr.Select(users).Count().ScalarE()
	require.NoError(t, err)
	sql, _ := builder.New().StringArgs(expr.Select(users.C("id"), p).Query())
	assert.Equal(t, "SELECT users.id, (SELECT COUNT(*) FROM users) FROM users", sql)
}
