package tree_test

import (
	"testing"

	"ofam.dev/ochazuke/traits"
	"ofam.dev/ochazuke/widgets/tree"
)

// After a filter narrows, the cursor rests on a match, not on an ancestor
// kept only as context; a selection that matches stays where it is.
func TestTreeFilterLandsOnAMatch(t *testing.T) {
	tm := tree.New(sampleFilterForest())
	tm.Folded = map[string]bool{}
	tm.Select("p1")
	tm.Filter("verifier", traits.MatchSubstring)
	if row, ok := tm.Focused(); !ok || row.ID != "gc1" {
		t.Fatalf("focused %+v after filtering, want the match gc1", row)
	}
	tm.Filter("", traits.MatchSubstring)
	tm.Select("p2")
	tm.Filter("cleanup", traits.MatchSubstring)
	if row, ok := tm.Focused(); !ok || row.ID != "p2" {
		t.Fatalf("focused %+v, want the matching selection p2 kept", row)
	}
	// A clause over a node's Fields narrows and lands the same way.
	tm = tree.New([]tree.Node{{ID: "a", Label: "A", Fields: map[string]any{"prio": "P1"},
		Children: []tree.Node{{ID: "b", Label: "B", Fields: map[string]any{"prio": "P2"}}}}})
	tm.Filter("prio:P2", traits.MatchSubstring)
	if row, ok := tm.Focused(); !ok || row.ID != "b" {
		t.Fatalf("focused %+v after prio:P2, want b", row)
	}
}
