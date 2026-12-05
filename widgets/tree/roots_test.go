package tree

import (
	"slices"
	"testing"
)

// rootsTree: p (3 children, one with 2 grandchildren) and q (1 child).
func rootsTree() *Model {
	return New([]Node{
		{ID: "p", Children: []Node{
			{ID: "p1"},
			{ID: "p2", Children: []Node{{ID: "p2a"}, {ID: "p2b"}}},
			{ID: "p3"},
		}},
		{ID: "q", Children: []Node{{ID: "q1"}}},
	})
}

func rootIDs(rs []Root) []string {
	out := make([]string, len(rs))
	for i, r := range rs {
		out[i] = r.ID
	}
	return out
}

func TestSelectionRootsNestedMarks(t *testing.T) {
	m := rootsTree()
	m.Marked = map[string]bool{"p2a": true, "p": true, "p2": true, "q1": true}
	got := m.SelectionRoots()
	if ids := rootIDs(got); !slices.Equal(ids, []string{"p", "q1"}) {
		t.Fatalf("roots = %v, want [p q1]", ids)
	}
	if want := []string{"p1", "p2", "p2a", "p2b", "p3"}; !slices.Equal(got[0].Descendants, want) {
		t.Fatalf("p descendants = %v, want %v", got[0].Descendants, want)
	}
	// The flat reading keeps every marked row.
	if flat := m.SelectedOrMarkedIDs(); len(flat) != 4 {
		t.Fatalf("flat = %v, want 4 rows", flat)
	}
}

func TestSelectionRootsMarkPlusVisualRange(t *testing.T) {
	m := rootsTree()
	m.Marked = map[string]bool{"q1": true}
	// A visual range over p2 and its two children.
	m.Select("p2")
	m.ToggleVisual()
	m.Select("p2b")
	if ids := rootIDs(m.SelectionRoots()); !slices.Equal(ids, []string{"p2", "q1"}) {
		t.Fatalf("roots = %v, want [p2 q1]", ids)
	}
	if got := m.SelectedIDs(); !slices.Equal(got, []string{"p2", "p2a", "p2b", "q1"}) {
		t.Fatalf("SelectedIDs = %v", got)
	}
}

func TestSelectionRootsFoldedParentBringsSubtree(t *testing.T) {
	m := rootsTree()
	m.Select("p2")
	m.Fold()
	got := m.SelectionRoots()
	if ids := rootIDs(got); !slices.Equal(ids, []string{"p2"}) {
		t.Fatalf("focused roots = %v, want [p2]", ids)
	}
	if !slices.Equal(got[0].Descendants, []string{"p2a", "p2b"}) {
		t.Fatalf("folded p2 descendants = %v", got[0].Descendants)
	}
	if ids := TopmostIDs(m.Nodes, []string{"x", "p2b", "p1"}); !slices.Equal(ids, []string{"p1", "p2b"}) {
		t.Fatalf("TopmostIDs = %v, want [p1 p2b]", ids)
	}
}
