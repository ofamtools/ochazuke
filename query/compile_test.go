package query

import (
	"slices"
	"strings"
	"testing"
	"time"
)

var testNow = time.Date(2026, 12, 2, 15, 0, 0, 0, time.UTC) // a Wednesday

func testFields() []FieldDef {
	return []FieldDef{
		{Name: "id", Type: "string", Groupable: Bool(false)},
		{Name: "kind", Type: "enum"},
		{Name: "title", Type: "string"},
		{Name: "workStatus", Type: "enum", Options: []Option{{Value: "todo"}, {Value: "done"}}},
		{Name: "priority", Type: "enum"},
		{Name: "due", Type: "time"},
		{Name: "tags", Type: "refs", Multi: true},
		{Name: "estimate", Type: "int"},
	}
}

type item = map[string]any

func testItems() []item {
	return []item{
		{"id": "t1", "kind": "task", "title": "Ship the parser", "workStatus": "todo", "priority": "P1", "due": testNow.AddDate(0, 0, -2), "tags": []string{"cli", "ui"}, "estimate": 3},
		{"id": "t2", "kind": "task", "title": "Old parser doc", "workStatus": "done", "priority": "P3", "due": testNow, "estimate": 10},
		{"id": "t3", "kind": "task", "title": "Fix bug", "workStatus": "blocked", "priority": "P0", "tags": []string{"ui"}, "estimate": 1},
		{"id": "t4", "kind": "task", "title": "Ship docs", "workStatus": "active", "priority": "P1", "due": testNow.AddDate(0, 0, 9)},
	}
}

func provider(items []item) Items {
	it := Items{Defs: testFields()}
	for _, m := range items {
		it.Getters = append(it.Getters, MapGetter(m))
	}
	return it
}

func ids(c Compiled, items []item) string {
	var out []string
	for _, i := range c.Order(provider(items)) {
		out = append(out, items[i]["id"].(string))
	}
	return strings.Join(out, " ")
}

// Each case names the items a filter keeps. Moved from matomeru
// data/query_expr_test.go (TestCompiledQueryMatches) onto the generic
// Getter.
func TestCompiledMatchesBooleanExpressions(t *testing.T) {
	clause := func(field string, values ...string) Token {
		return Token{Kind: TokenClause, Field: field, Values: values}
	}
	not := func(tok Token) Token { tok.Invert = true; return tok }
	all := func(tok Token) Token { tok.All = true; return tok }
	op := func(name string) Token { return Token{Kind: TokenOp, Op: name} }
	and, or, neg := op(OpAnd), op(OpOr), op(OpNot)
	open, shut := Token{Kind: TokenLParen}, Token{Kind: TokenRParen}
	todo, done, blocked := clause("workStatus", "todo"), clause("workStatus", "done"), clause("workStatus", "blocked")
	p0, p1, p3 := clause("priority", "P0"), clause("priority", "P1"), clause("priority", "P3")

	cases := []struct {
		name   string
		tokens []Token
		want   string
	}{
		{"no filter", nil, "t1 t2 t3 t4"},
		{"one clause", []Token{p1}, "t1 t4"},
		{"values compare without case", []Token{clause("priority", "p1")}, "t1 t4"},
		{"any of several values", []Token{clause("workStatus", "todo", "done")}, "t1 t2"},
		{"all of several values, free text", []Token{all(clause("title", "ship", "parser"))}, "t1"},
		{"any of several values, free text", []Token{clause("title", "ship", "parser")}, "t1 t2 t4"},
		{"all of several values, exact field", []Token{all(clause("priority", "P1", "P3"))}, ""},
		{"inverted clause", []Token{not(p1)}, "t2 t3"},
		{"and", []Token{p1, and, todo}, "t1"},
		{"or", []Token{p0, or, p3}, "t2 t3"},
		{"false left of and, then or", []Token{blocked, and, p1, or, done}, "t2"},
		{"and binds tighter than or", []Token{todo, or, done, and, p3, or, blocked}, "t1 t2 t3"},
		{"parentheses override precedence", []Token{open, p1, or, p3, shut, and, done}, "t2"},
		{"nested parentheses", []Token{open, open, todo, or, done, shut, and, not(p3), shut, or, blocked}, "t1 t3"},
		{"not operator on a group", []Token{neg, open, p1, or, p3, shut}, "t3"},
		{"not binds tighter than or", []Token{neg, p1, or, todo}, "t1 t2 t3"},
		{"double not", []Token{neg, neg, p1}, "t1 t4"},
		{"adjacent clauses are joined by and", []Token{p1, todo}, "t1"},
		{"unclosed parenthesis closes at the end", []Token{open, p1, or, p3, and, done}, "t1 t2 t4"},
		{"parenthesis that closes nothing is skipped", []Token{p1, shut, and, todo}, "t1"},
		{"empty parentheses are no operand", []Token{open, shut, and, p1}, "t1 t4"},
		{"trailing operator is dropped", []Token{p1, and}, "t1 t4"},
		{"leading operator is dropped", []Token{or, p1}, "t1 t4"},
		{"clause without values is ignored", []Token{p1, and, clause("workStatus")}, "t1 t4"},
		{"unknown operator is skipped", []Token{p1, op("XOR"), todo}, "t1"},
		{"multi-valued field", []Token{clause("tags", "ui")}, "t1 t3"},
	}
	for _, tc := range cases {
		c := CompileAt(Spec{Tokens: tc.tokens}, testFields(), testNow)
		if got := ids(c, testItems()); got != tc.want {
			t.Errorf("%s: %s kept %q, want %q", tc.name, Spec{Tokens: tc.tokens}.FilterSummary(), got, tc.want)
		}
		if c.HasFilter() != (Spec{Tokens: tc.tokens}).HasFilter() {
			t.Errorf("%s: HasFilter disagrees with the spec", tc.name)
		}
	}
}

// TestClauseOps covers every clause operator once.
func TestClauseOps(t *testing.T) {
	cl := func(field, op string, values ...string) Token {
		return Token{Kind: TokenClause, Field: field, Op: op, Values: values}
	}
	cases := []struct {
		tok  Token
		want string
	}{
		{cl("workStatus", ClauseIn, "todo", "done"), "t1 t2"},
		{cl("tags", ClauseAll, "cli", "ui"), "t1"},
		{cl("title", ClauseEq, "fix bug"), "t3"},
		{cl("title", ClauseContains, "parser"), "t1 t2"},
		{cl("title", ClausePrefix, "ship"), "t1 t4"},
		{cl("title", ClauseRegex, "^(fix|old)"), "t2 t3"},
		{cl("title", ClauseFuzzy, "shdc"), "t4"},
		{cl("due", ClauseEmpty), "t3"},
		{cl("due", ClauseNotEmpty), "t1 t2 t4"},
		{cl("estimate", ClauseGt, "3"), "t2"},
		{cl("estimate", ClauseGte, "3"), "t1 t2"},
		{cl("estimate", ClauseLt, "3"), "t3"},
		{cl("estimate", ClauseLte, "3"), "t1 t3"},
		{cl("estimate", ClauseBetween, "2", "10"), "t1 t2"},
		{cl("due", ClauseLt, "2026-12-01"), "t1"},
		{cl("due", ClauseWithin, "today"), "t2"},
		{cl("due", ClauseWithin, "overdue"), "t1"},
		{cl("due", ClauseWithin, "this-week"), "t1 t2"},
		{cl("due", ClauseWithin, "+10d"), "t2 t4"},
		{cl("due", ClauseWithin, "7d"), "t1 t2"},
	}
	for _, tc := range cases {
		c := CompileAt(Spec{Tokens: []Token{tc.tok}}, testFields(), testNow)
		if got := ids(c, testItems()); got != tc.want {
			t.Errorf("%s %s %v kept %q, want %q", tc.tok.Field, tc.tok.ClauseOp(), tc.tok.Values, got, tc.want)
		}
	}
	if !slices.Equal(ClauseOps, sortedOps(clauseBuilders)) {
		t.Errorf("ClauseOps %v does not list every evaluator", ClauseOps)
	}
}

func sortedOps(m map[string]func(Token, FieldDef, time.Time) func(Value) bool) []string {
	var out []string
	for _, op := range ClauseOps {
		if _, ok := m[op]; ok {
			out = append(out, op)
		}
	}
	return out
}

func TestTextClauseSortAndGroups(t *testing.T) {
	spec := Spec{
		Text:  TextClause{Query: "ship"},
		Sort:  []Key{{Field: "estimate", Dir: DirDesc}},
		Group: []Key{{Field: "priority", Dir: DirAsc}, {Field: "tags"}},
	}
	items := append(testItems(), item{"id": "t5", "title": "Ship again", "priority": "P10", "estimate": 2})
	c := CompileAt(spec, testFields(), testNow)
	res := c.Run(provider(items))
	got := []string{}
	for _, g := range res.Groups {
		var kids []string
		for _, k := range g.Children {
			kids = append(kids, k.Key+"="+itemsOf(items, k.Items))
		}
		got = append(got, g.Key+"("+strings.Join(kids, ";")+")")
	}
	// P1 before P10 (natural order); within P1, t1 (estimate 3) before t4
	// (no estimate: empty sorts last); t1 sits in both tag groups.
	if want := "P1(cli=t1;ui=t1;=t4) P10(=t5)"; strings.Join(got, " ") != want {
		t.Errorf("groups = %q, want %q", strings.Join(got, " "), want)
	}
	if res.Total != 5 || len(res.Order) != 3 {
		t.Errorf("total %d order %v", res.Total, res.Order)
	}
}

func itemsOf(items []item, idx []int) string {
	var out []string
	for _, i := range idx {
		out = append(out, items[i]["id"].(string))
	}
	return strings.Join(out, ",")
}
