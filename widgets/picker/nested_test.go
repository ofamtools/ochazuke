package picker

import (
	"testing"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/traits"
	"ofam.dev/ochazuke/ui"
)

// TestNestedPickerDrillsInPlace covers the nested prop: an item with
// HasChildren drills (picker.drill, or confirm with DrillOnConfirm) into
// the level Children gives, picker.back steps out and refocuses it, the
// title becomes a breadcrumb, and the node declares trait "nested" with
// the facts its rows guard on. A flat picker is unchanged.
func TestNestedPickerDrillsInPlace(t *testing.T) {
	m := New("Sections", []Item{{ID: "a", Title: "A"}, {ID: "b", Title: "B", HasChildren: true}})
	if v := m.View("p"); len(v.Traits) != 4 || v.Facts["canDrillDown"] != nil {
		t.Fatalf("flat picker changed: traits=%v facts=%v", v.Traits, v.Facts)
	}
	m.Children = func(it Item) (Level, bool) {
		return Level{Title: it.Title, Items: []Item{{ID: it.ID + "1", Title: it.Title + " one"}}}, true
	}
	m.HandleCommand(core.Command{ID: "motion.down"})
	m.HandleCommand(core.Command{ID: CmdDrill})
	v := m.View("p")
	if m.Depth() != 1 || v.Title != "B" || ui.TrailPath(v.TrailCrumbs(), "") != "Sections › B" || v.TrailCrumbs()[0].Command != CmdBack || v.Facts["canStepBack"] != true || v.Traits[4] != traits.TraitNested {
		t.Fatalf("drill: depth=%d title=%q facts=%v traits=%v", m.Depth(), v.Title, v.Facts, v.Traits)
	}
	if it, picked := m.HandleCommand(core.Command{ID: CmdConfirm}); it == nil || it.ID != "b1" || !picked {
		t.Fatalf("confirm on a leaf picks it: %+v", it)
	}
	m.HandleCommand(core.Command{ID: CmdBack})
	root := m.View("p")
	if f, _ := m.Focused(); m.Depth() != 0 || f.ID != "b" || root.Title != "Sections" || root.TrailCrumbs() != nil {
		t.Fatalf("step out: depth=%d focused=%s", m.Depth(), f.ID)
	}
	m.DrillOnConfirm = true
	if it, _ := m.HandleCommand(core.Command{ID: CmdConfirm}); it != nil || m.Depth() != 1 {
		t.Fatalf("DrillOnConfirm: picked=%v depth=%d", it, m.Depth())
	}
}
