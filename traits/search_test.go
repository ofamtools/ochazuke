package traits

import (
	"reflect"
	"testing"

	"ofam.dev/ochazuke/core"
)

func TestMatchRangesEveryOccurrence(t *testing.T) {
	cases := []struct {
		mode  MatchMode
		query string
		text  string
		want  []RuneRange
	}{
		{MatchSubstring, "ab", "xAbyabab", []RuneRange{{1, 3}, {4, 6}, {6, 8}}},
		{MatchSubstring, "aa", "aaaa", []RuneRange{{0, 2}, {2, 4}}},
		{MatchSubstring, "zz", "abc", nil},
		{MatchRegex, "b+", "abbcb", []RuneRange{{1, 3}, {4, 5}}},
		{MatchRegex, "é.", "éaxéb", []RuneRange{{0, 2}, {3, 5}}},
		{MatchRegex, "(", "abc", nil},
		{MatchFuzzy, "ace", "abcde", []RuneRange{{0, 1}, {2, 3}, {4, 5}}},
		{MatchFuzzy, "ab", "xaby", []RuneRange{{1, 3}}},
	}
	for _, tc := range cases {
		m, _ := CompileFilter(tc.query, tc.mode, FilterConfig{})
		if got := m.MatchRanges(tc.text); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s %q in %q = %v, want %v", tc.mode, tc.query, tc.text, got, tc.want)
		}
	}
}

func TestMultiMatcherRangesMergeAndRequireEveryTerm(t *testing.T) {
	mm, _ := CompileMultiTerm("auth bug", MatchSubstring, FilterConfig{})
	if got, want := mm.MatchRanges("auth bug in authbug"), []RuneRange{{0, 4}, {5, 8}, {12, 19}}; !reflect.DeepEqual(got, want) {
		t.Errorf("ranges = %v, want %v", got, want)
	}
	if got := mm.MatchRanges("auth only"); got != nil {
		t.Errorf("a text missing a term must not highlight, got %v", got)
	}
}

func TestSearchStepWrapAndDirection(t *testing.T) {
	st := SearchState{Query: "x", Matches: make([]SearchMatch, 3), Index: 2}
	if got := SearchStep(st, 1, true); got.Index != 0 || !got.Wrapped {
		t.Errorf("wrap forward = %d wrapped=%v", got.Index, got.Wrapped)
	}
	if got := SearchStep(st, 1, false); got.Index != 2 || got.Wrapped {
		t.Errorf("no wrap stops at end = %d", got.Index)
	}
	st.Index = 0
	if got := SearchStep(st, -1, true); got.Index != 2 || !got.Wrapped {
		t.Errorf("wrap back = %d", got.Index)
	}
	st.Direction = SearchBack
	if got := SearchStep(st, 1, true); got.Index != 2 {
		t.Errorf("back direction flips next: %d", got.Index)
	}
	if got := SearchStep(SearchState{}, 1, true); got.Index != 0 {
		t.Errorf("no matches: %d", got.Index)
	}
}

func TestSearchFromCursor(t *testing.T) {
	ms := []SearchMatch{{Pos: 2}, {Pos: 5}, {Pos: 9}}
	checks := []struct {
		cursor int
		dir    SearchDirection
		want   int
	}{
		{0, SearchForward, 0}, {5, SearchForward, 1}, {6, SearchForward, 2}, {10, SearchForward, 0},
		{6, SearchBack, 1}, {1, SearchBack, 2},
	}
	for _, c := range checks {
		if got := SearchFrom(ms, c.cursor, c.dir); got != c.want {
			t.Errorf("SearchFrom(%d,%s) = %d, want %d", c.cursor, c.dir, got, c.want)
		}
	}
	if SearchFrom(nil, 0, SearchForward) != -1 {
		t.Error("empty matches should give -1")
	}
	f := SearchFacts(SearchState{Query: "a", Matches: ms, Index: 1})
	if f["matchIndex"] != 2 || f["matchCount"] != 3 || f["hasSearch"] != true {
		t.Errorf("facts = %v", f)
	}
}

type forestNode struct {
	label string
	kids  []forestNode
	ctx   bool
}

func TestFilterForestKeepsAncestorsAsContext(t *testing.T) {
	roots := []forestNode{
		{label: "a", kids: []forestNode{{label: "a1"}, {label: "match"}}},
		{label: "b", kids: []forestNode{{label: "b1"}}},
		{label: "match-root", kids: []forestNode{{label: "c1"}}},
	}
	got := FilterForest(roots,
		func(n forestNode) bool { return len(n.label) >= 5 && n.label[:5] == "match" },
		func(n forestNode) []forestNode { return n.kids },
		func(n forestNode, kids []forestNode, mark ForestMark) forestNode {
			n.kids, n.ctx = kids, mark.Context
			return n
		})
	want := []forestNode{
		{label: "a", ctx: true, kids: []forestNode{{label: "match"}}},
		{label: "match-root"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("FilterForest = %+v, want %+v", got, want)
	}
}

// TestSlashLayoutsFromSettings checks the trait rows load from data and
// that "settings.keys.slash" in a guard picks the layout.
func TestSlashLayoutsFromSettings(t *testing.T) {
	km, err := core.NewKeymap([]core.Mode{{Name: "normal"}}, AllTraitBindings("normal"))
	if err != nil {
		t.Fatal(err)
	}
	frames := func(collection bool) []core.ContextFrame {
		facts := map[string]any{"collection": collection}
		return []core.ContextFrame{{Scope: TraitScope(TraitFilter), Facts: facts}, {Scope: TraitScope(TraitSearch), Facts: facts}}
	}
	cases := []struct {
		layout     any
		collection bool
		key, want  string
	}{
		{nil, true, "/", "filter.start"}, {nil, false, "/", "search.start"},
		{"component", true, "\\", "search.start"}, {"component", false, "\\", "filter.start"},
		{"search", true, "/", "search.start"}, {"search", true, "\\", "filter.start"},
		{"filter", false, "/", "filter.start"}, {"filter", false, "\\", "search.start"},
	}
	for _, tc := range cases {
		km.Settings = func() map[string]any { return map[string]any{"keys.slash": tc.layout} }
		res := km.Resolve(core.KeyQuery{Chain: frames(tc.collection), Mode: "normal", Key: tc.key})
		if res.Command == nil || res.Command.ID != tc.want {
			t.Errorf("layout=%v collection=%v %s -> %+v, want %s", tc.layout, tc.collection, tc.key, res.Command, tc.want)
		}
	}
}
