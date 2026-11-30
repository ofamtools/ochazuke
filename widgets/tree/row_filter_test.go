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
// included), and RowFilterFlat lists only the matches.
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
	m.RowFilterFlat = true
	rows := m.Flatten()
	if len(rows) != 1 || rows[0].ID != "gc1" || rows[0].Depth != 0 {
		t.Fatalf("flat: got %+v", rows)
	}
}
