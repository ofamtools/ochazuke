package query

import (
	"encoding/json"
	"reflect"
	"testing"

	"ofam.dev/ochazuke/traits"
)

func TestTextFormRoundTrip(t *testing.T) {
	cl := func(field, op string, invert bool, values ...string) Token {
		return Token{Kind: TokenClause, Field: field, Op: op, Invert: invert, Values: values}
	}
	and, or := Token{Kind: TokenOp, Op: OpAnd}, Token{Kind: TokenOp, Op: OpOr}
	spec := Spec{
		Text: TextClause{Query: `auth "two words"`, Mode: traits.MatchFuzzy},
		Tokens: []Token{
			cl("workStatus", "", false, "todo", "in progress"), and,
			cl("priority", ClauseNotEmpty, false), and,
			{Kind: TokenOp, Op: OpNot}, {Kind: TokenLParen, Op: OpOr},
			cl("title", ClauseRegex, false, "^fix"), or, cl("tags", ClauseAll, true, "a", "b"),
			{Kind: TokenRParen}, and,
			cl("due", ClauseWithin, false, "overdue"), and,
			cl("estimate", ClauseBetween, false, "1", "5"), and,
			cl("estimate", ClauseGte, false, "2"),
		},
		Sort:  []Key{{Field: "priority", Dir: DirAsc}, {Field: "due", Dir: DirDesc}},
		Group: []Key{{Field: "kind"}, {Field: "workStatus", Dir: DirDesc}, {Field: "tags", Values: []string{"A", "two words", "G"}}},
	}
	text := FormatText(spec)
	want := `auth "two words" @mode:fuzzy workStatus:todo,"in progress" !priority: ! any( title~/^fix/ | !tags:all(a,b) ) due:overdue estimate:1..5 estimate>=2 @sort:priority,-due @group:kind,-workStatus,tags=A|"two words"|G`
	if text != want {
		t.Errorf("FormatText =\n%s\nwant\n%s", text, want)
	}
	if got := ParseText(text, testFields()); !reflect.DeepEqual(got, spec) {
		t.Errorf("ParseText(FormatText) =\n%+v\nwant\n%+v", got, spec)
	}
	// A listed level, and the older "|" between levels, both read.
	if got := ParseText("@group:kind,tag=A|C|G", nil).Group; !reflect.DeepEqual(got, []Key{{Field: "kind"}, {Field: "tag", Values: []string{"A", "C", "G"}}}) {
		t.Errorf("listed group level = %+v", got)
	}
	if got := ParseText("@group:kind|-tag", nil).Group; !reflect.DeepEqual(got, []Key{{Field: "kind"}, {Field: "tag", Dir: DirDesc}}) {
		t.Errorf("levels split at | = %+v", got)
	}
	// A colon word whose field is not declared stays text.
	if got := ParseText("see http://x priority:P1", testFields()); got.Text.Query != "see http://x" || len(got.Tokens) != 1 {
		t.Errorf("undeclared field = %+v", got)
	}
}

func TestTextShorthands(t *testing.T) {
	opt := TextOptions{Shorthands: map[string]string{"#": "tag", "##": "title"}}
	got := ParseTextWith(`fix #urgent !#later ##draft # #nope:x "#quoted"`, nil, opt)
	want := []Token{
		{Kind: TokenClause, Field: "tag", Values: []string{"urgent"}}, {Kind: TokenOp, Op: OpAnd},
		{Kind: TokenClause, Field: "tag", Invert: true, Values: []string{"later"}}, {Kind: TokenOp, Op: OpAnd},
		{Kind: TokenClause, Field: "title", Values: []string{"draft"}}, {Kind: TokenOp, Op: OpAnd},
		{Kind: TokenClause, Field: "tag", Values: []string{"nope:x"}},
	}
	if !reflect.DeepEqual(got.Tokens, want) || got.Text.Query != `fix # "#quoted"` {
		t.Errorf("shorthands = %+v text %q", got.Tokens, got.Text.Query)
	}
	// An undeclared shorthand field keeps the word as text; no options is the
	// plain syntax.
	if got := ParseTextWith("#urgent", testFields(), opt); got.Text.Query != "#urgent" || len(got.Tokens) != 0 {
		t.Errorf("undeclared shorthand field = %+v", got)
	}
	if got := ParseText("#urgent", nil); got.Text.Query != "#urgent" || len(got.Tokens) != 0 {
		t.Errorf("no shorthands = %+v", got)
	}
}

func TestSpecReadsOldJSON(t *testing.T) {
	var q Spec
	old := `{"tokens":[{"kind":"clause","field":"priority","values":["P1"],"all":true}],"groupBy":"workStatus","groupSortDir":"desc","sortBy":"title","sortDir":""}`
	if err := json.Unmarshal([]byte(old), &q); err != nil {
		t.Fatal(err)
	}
	want := Spec{
		Tokens: []Token{{Kind: TokenClause, Field: "priority", Values: []string{"P1"}, All: true}},
		Sort:   []Key{{Field: "title", Dir: DirAsc}},
		Group:  []Key{{Field: "workStatus", Dir: DirDesc}},
	}
	if !reflect.DeepEqual(q, want) {
		t.Errorf("old JSON = %+v, want %+v", q, want)
	}
	b, _ := json.Marshal(q)
	if got := string(b); got != `{"tokens":[{"kind":"clause","field":"priority","values":["P1"],"all":true}],"sort":[{"field":"title","dir":"asc"}],"group":[{"field":"workStatus","dir":"desc"}]}` {
		t.Errorf("new JSON = %s", got)
	}
}
