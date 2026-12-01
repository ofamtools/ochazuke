package tree_test

import (
	"reflect"
	"testing"

	"ofam.dev/ochazuke/traits"
	"ofam.dev/ochazuke/widgets/tree"
)

func visibleIDs(m *tree.Model) []string {
	var out []string
	for _, r := range m.Flatten() {
		out = append(out, r.ID)
	}
	return out
}

// A matching node shows with its ancestors (the tree keeps its shape, folds
// included), and FlatMatches lists only the matches.
func TestRowFilterKeepsAncestors(t *testing.T) {
	m := tree.New(sampleFilterForest())
	m.Folded = map[string]bool{"p1": true}
	m.SetRowFilter(traits.RowFilter{Key: "verify", Match: func(s traits.RowSubject) bool { return s.ID == "gc1" }})
	if got, want := visibleIDs(m), []string{"p1", "c1", "gc1"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("tree shape: got %v want %v", got, want)
	}
	if f := m.ContextFrame("", "t").Facts; f["rowFilterActive"] != true || f["rowFilterMatches"] != 1 {
		t.Fatalf("facts: %v", f)
	}
	m.FlatMatches = true
	rows := m.Flatten()
	if len(rows) != 1 || rows[0].ID != "gc1" || rows[0].Depth != 0 {
		t.Fatalf("flat: got %+v", rows)
	}
	// FlatMatches applies to the text query alone too.
	m.SetRowFilter(traits.RowFilter{})
	m.SetQuery("status:todo")
	if got, want := visibleIDs(m), []string{"c1", "gc1", "p2"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("flat text query: got %v want %v", got, want)
	}
	if f := m.ContextFrame("", "t").Facts; f["flatMatches"] != true || f["rowFilterActive"] != false {
		t.Fatalf("flat facts: %v", f)
	}
}
