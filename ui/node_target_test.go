package ui

import (
	"testing"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/traits"
)

type fakeTarget struct{ got []string }

func (f *fakeTarget) HandleMotion(cmd core.Command) bool {
	f.got = append(f.got, cmd.ID)
	return true
}

// TestNodeTargetsMoveARawTable: a table node drawn straight from view data
// (no widget model, no declared traits) gets row motions through the
// generic adapter, dispatched by node ID from the focus path; a node whose
// ID a widget registered stays the widget's; the host may still move the
// cursor prop itself; a node that leaves the view drops its target.
func TestNodeTargetsMoveARawTable(t *testing.T) {
	var rows []any
	for i := range 40 {
		rows = append(rows, []any{rowLabel(i)})
	}
	table := func(id string, sel int) ViewNode {
		return ViewNode{ID: id, Kind: KindTable, Focusable: true, Props: map[string]any{"columns": []any{"name"}, "rows": rows, "selected": sel}}
	}
	page := ViewNode{ID: "page", Kind: KindVStack, Children: []ViewNode{table("rows", 0), table("owned", 3)}}

	reg := traits.NewTargetRegistry()
	widget := &fakeTarget{}
	reg.Register("owned", widget)
	targets := NewNodeTargets()
	r := NewRenderer(0)
	frame := func(root ViewNode) ViewNode {
		bound := targets.Bind(root, "rows", reg)
		_, solved := r.Render(bound, DefaultDarkTheme(), "rows", 30, 24)
		targets.Observe(solved)
		return bound
	}
	bound := frame(page)
	if page.Children[0].Props["selected"] != 0 || page.Children[0].Facts != nil {
		t.Fatalf("Bind changed the caller's node: %+v", page.Children[0])
	}

	id, ok := reg.Dispatch(TargetPath(bound, "rows"), core.Command{ID: "motion.half.down"})
	if !ok || id != "rows" {
		t.Fatalf("dispatch = %q, %v; want rows, true", id, ok)
	}
	bound = frame(page)
	half := targets.Get("rows").State.Height / 2
	if got := bound.Children[0].Props["selected"]; half < 1 || got != half {
		t.Fatalf("after motion.half.down selected = %v, want %d", got, half)
	}
	if bound.Children[0].Facts["atTop"] != false || bound.Children[0].Facts["total"] != 40 {
		t.Errorf("facts = %v", bound.Children[0].Facts)
	}
	reg.Dispatch([]string{"rows"}, core.Command{ID: "motion.bottom"})
	if bound = frame(page); bound.Children[0].Props["selected"] != 39 || bound.Children[0].Facts["atBottom"] != true {
		t.Errorf("after motion.bottom: selected %v, atBottom %v", bound.Children[0].Props["selected"], bound.Children[0].Facts["atBottom"])
	}

	if reg.Get("owned") != widget || targets.Get("owned") != nil || bound.Children[1].Props["selected"] != 3 {
		t.Errorf("the widget-owned node was adapted")
	}

	page.Children[0] = table("rows", 7) // the host moves the cursor itself
	if bound = frame(page); bound.Children[0].Props["selected"] != 7 {
		t.Errorf("host cursor change: selected = %v, want 7", bound.Children[0].Props["selected"])
	}

	page.Children = page.Children[1:]
	frame(page)
	if targets.Get("rows") != nil || reg.Get("rows") != nil {
		t.Errorf("a target outlived its node")
	}
}

// TestNodeTargetsCountOpenTreeNodes: a raw tree counts the children of an
// open node and skips those of a closed one, so motion.bottom lands on the
// last visible node.
func TestNodeTargetsCountOpenTreeNodes(t *testing.T) {
	closed := false
	nodes := []TreeNode{
		{Label: "a", Children: []TreeNode{{Label: "a1"}, {Label: "a2"}}},
		{Label: "b", Expanded: &closed, Children: []TreeNode{{Label: "b1"}}},
		{Label: "c"},
	}
	n := ViewNode{ID: "t", Kind: KindTree, Focusable: true, Props: map[string]any{"nodes": nodes}}
	targets := NewNodeTargets()
	reg := traits.NewTargetRegistry()
	targets.Bind(n, "t", reg)
	reg.Dispatch([]string{"t"}, core.Command{ID: "motion.bottom"})
	if got := targets.Bind(n, "t", reg).Props["selected"]; got != 4 {
		t.Errorf("motion.bottom selected = %v, want 4 (a, a1, a2, b, c)", got)
	}
}
