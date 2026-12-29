//
// Use and distribution licensed under the Apache license version 2.
//
// See the COPYING file in the root project directory for full text.
//

package benchmark_test

import (
	"testing"

	"github.com/jaypipes/sqlb"
	"github.com/jaypipes/sqlb/internal/builder"
	"github.com/jaypipes/sqlb/internal/testutil"
	"github.com/stretchr/testify/assert"
)

// Reuse table metadata as an application would after reflection at startup.
var (
	articles = testutil.T("articles")
	users    = testutil.T("users")
)

func selectArticles(author string, limit int) (string, []interface{}) {
	q := sqlb.Select(articles.C("id"), users.C("name")).
		Join(users, sqlb.Equal(articles.C("author"), users.C("id")))
	if author != "" {
		q.Where(sqlb.Equal(users.C("name"), author))
	}
	q.OrderBy(articles.C("id").Desc()).Limit(limit)
	return builder.New().StringArgs(q.Query())
}

func selectArticlesManual(author string, limit int) (string, []interface{}) {
	qs := "SELECT articles.id, users.name FROM articles JOIN users ON articles.author = users.id"
	args := make([]interface{}, 0, 2)
	if author != "" {
		qs += " WHERE users.name = ?"
		args = append(args, author)
	}
	qs += " ORDER BY articles.id DESC LIMIT ?"
	return qs, append(args, limit)
}

var articleCases = []struct {
	name   string
	author string
	limit  int
}{
	{"All", "", 10},
	{"ByAuthor", "O'Connor", 25},
}

func TestSelectArticles(t *testing.T) {
	for _, tc := range articleCases {
		t.Run(tc.name, func(t *testing.T) {
			wantSQL, wantArgs := selectArticlesManual(tc.author, tc.limit)
			gotSQL, gotArgs := selectArticles(tc.author, tc.limit)
			assert.Equal(t, wantSQL, gotSQL)
			assert.Equal(t, wantArgs, gotArgs)
		})
	}
}

// Keep both results live, just as they would be when passed to database/sql.
var (
	queryString string
	queryArgs   []interface{}
)

func BenchmarkSelectArticles(b *testing.B) {
	for _, tc := range articleCases {
		b.Run(tc.name+"/manual", func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				queryString, queryArgs = selectArticlesManual(tc.author, tc.limit)
			}
		})
		b.Run(tc.name+"/sqlb", func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				queryString, queryArgs = selectArticles(tc.author, tc.limit)
			}
		})
	}
}
