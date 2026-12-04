package query

import (
	"slices"
	"strings"
	"testing"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/traits"
)

func rowSubjects() []traits.RowSubject {
	mk := func(id, title, status, prio string, starred bool, tags ...string) traits.RowSubject {
		return traits.RowSubject{
			ID: id, Ref: &core.Ref{Kind: "task", ID: id}, Scope: "task",
			Fields: map[string]any{"title": title, "status": status, "prio": prio, "tag": tags},
			Facts:  map[string]any{"starred": starred},
			Texts:  []string{title, status},
		}
	}
	return []traits.RowSubject{
		mk("1", "auth flow", "active", "P1", true, "tag:a"),
		mk("2", "billing", "done", "P1", false, "tag:b"),
		mk("3", "cache", "active", "P2", false, "tag:a", "tag:b"),
		mk("4", "docs", "archived", "P2", true),
		mk("5", "edge:case", "active", "P3", false),
	}
}

// One "/" line syntax for every list: free text over what a row draws,
// clauses over any field or fact it holds (drawn or not), the table's
// shorthand (!word, a|b, field!=v) folded into the query syntax.
func TestRowQueryMatchesAnyFieldOfARow(t *testing.T) {
	rows := rowSubjects()
	fields := RowFieldDefs(":", nil, slices.Values(rows))
	if plain := RowFieldDefs("just words", nil, slices.Values(rows)); len(plain) != len(RowFieldNames) {
		t.Errorf("a line of plain words walked the rows: %v", plain)
	}
	for _, tc := range []struct {
		line string
		mode traits.MatchMode
		want string
	}{
		{"active !done", "", "1,3,5"},
		{"cache|docs !archived", "", "3"},
		{"status:active prio:P1|P2", "", "1,3"},
		{"status!=active", "", "2,4"},
		{"status:!active", "", "2,4"},
		{"edge:case", "", "5"},
		{"prio:P2", "", "3,4"},             // a field no text draws
		{"starred:true", "", "1,4"},        // a fact
		{"tag:tag:b", "", "2,3"},           // a multi-valued relation field
		{"!tag:", "", "1,2,3"},             // has any tag
		{"kind:task id:3", "", "3"},        // the row's ref and id
		{"Status:Active prio:p1", "", "1"}, // names and values in any case
		{"ath", traits.MatchFuzzy, "1"},
		{`^(auth|docs)`, traits.MatchRegex, "1,4"},
	} {
		q := CompileRowQuery(tc.line, tc.mode, "", fields)
		var got []string
		for _, s := range rows {
			if q.Match(s) {
				got = append(got, s.ID)
			}
		}
		if g := strings.Join(got, ","); g != tc.want {
			t.Errorf("%q (%s): got %s, want %s", tc.line, tc.mode, g, tc.want)
		}
	}
	if q := CompileRowQuery("(", traits.MatchRegex, "", fields); q.Err() == "" {
		t.Error("an invalid regex reports no error")
	}
	// An app's every-property text ("*") is what free text matches when a
	// row carries it.
	s := traits.RowSubject{Fields: map[string]any{AnyField: "hidden note"}, Texts: []string{"title"}}
	if !CompileRowQuery("hidden", "", "", fields).Match(s) {
		t.Error("free text did not match the row's * text")
	}
}
