package ui

import (
	"reflect"
	"testing"
)

func focusPage(extra ...ViewNode) ViewNode {
	kids := []ViewNode{
		{Kind: KindPanel, ID: "side", Children: []ViewNode{
			{Kind: KindTree, ID: "nav", Focusable: true},
		}},
		{Kind: KindPanel, ID: "main", Facts: map[string]any{"focusRegion": true}, Children: []ViewNode{
			{Kind: KindTable, ID: "rows", Focusable: true},
			{Kind: KindText, Focusable: true}, // no ID: not a focus target
			{Kind: KindInput, ID: "note", Focusable: true},
		}},
	}
	return ViewNode{Kind: KindHStack, ID: "page", Children: append(kids, extra...)}
}

func focusOverlay(id string, kids ...ViewNode) ViewNode {
	return ViewNode{Kind: KindOverlay, ID: id, Children: kids}
}

func TestFocusablesOrderAndRegions(t *testing.T) {
	got := Focusables(focusPage(), []string{"side"})
	want := []FocusNode{{"nav", "side"}, {"rows", "main"}, {"note", "main"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Focusables = %v, want %v", got, want)
	}
}

func TestFocusablesTrappedByTopmostBoundary(t *testing.T) {
	first := focusOverlay("first", ViewNode{Kind: KindInput, ID: "first.in", Focusable: true})
	top := focusOverlay("top",
		ViewNode{Kind: KindPanel, ID: "top.body", Children: []ViewNode{
			{Kind: KindInput, ID: "top.a", Focusable: true},
			{Kind: KindInput, ID: "top.b", Focusable: true},
		}})
	passive := focusOverlay("toast", ViewNode{Kind: KindText, ID: "toast.1"})

	// The last overlay with a focusable node traps; a passive one drawn above it does not.
	got := Focusables(focusPage(first, top, passive), []string{"top.body"})
	want := []FocusNode{{"top.a", "top.body"}, {"top.b", "top.body"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("trapped Focusables = %v, want %v", got, want)
	}

	// A passive overlay alone traps nothing and is itself skipped.
	if got := Focusables(focusPage(passive), nil); len(got) != 3 || got[0].ID != "nav" {
		t.Fatalf("passive overlay changed the page focusables: %v", got)
	}

	// An overlay nested in the content is the topmost boundary.
	nested := focusOverlay("outer",
		ViewNode{Kind: KindInput, ID: "outer.in", Focusable: true},
		focusOverlay("inner", ViewNode{Kind: KindInput, ID: "inner.in", Focusable: true}))
	if got, want := Focusables(focusPage(nested), nil), []FocusNode{{ID: "inner.in"}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("nested Focusables = %v, want %v", got, want)
	}

	// An "isolate" fact makes any node a boundary.
	pane := ViewNode{Kind: KindPanel, ID: "pane", Facts: map[string]any{"isolate": true}, Children: []ViewNode{
		{Kind: KindInput, ID: "pane.in", Focusable: true},
	}}
	if got, want := Focusables(focusPage(pane), nil), []FocusNode{{ID: "pane.in"}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("isolate Focusables = %v, want %v", got, want)
	}
}

func TestFocusablesSkipIsolateBoundaries(t *testing.T) {
	isolate := map[string]any{"isolate": true, "focusRegion": true}
	// A boundary with nothing focusable traps nothing and adds no nodes.
	passive := ViewNode{Kind: KindPanel, ID: "passive", Facts: isolate, Children: []ViewNode{{Kind: KindText, ID: "passive.text"}}}
	if got, want := Focusables(focusPage(passive), []string{"side"}), []FocusNode{{"nav", "side"}, {"rows", "main"}, {"note", "main"}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("passive isolate Focusables = %v, want %v", got, want)
	}
	// A passive boundary nested in the trapping one is not walked: it starts no region there.
	top := focusOverlay("top",
		ViewNode{Kind: KindPanel, ID: "top.passive", Facts: isolate, Children: []ViewNode{{Kind: KindText, ID: "top.text"}}},
		ViewNode{Kind: KindInput, ID: "top.in", Focusable: true})
	if got, want := Focusables(focusPage(top), nil), []FocusNode{{ID: "top.in"}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("nested isolate Focusables = %v, want %v", got, want)
	}
}

func TestPrefixNodeIDsLeavesSharedTreeAlone(t *testing.T) {
	src := ViewNode{Kind: KindVStack, ID: "body", Children: []ViewNode{
		{Kind: KindText}, // empty IDs stay empty
		{Kind: KindPanel, ID: "p", Children: []ViewNode{{Kind: KindInput, ID: "in"}}},
	}}
	cp := src
	PrefixNodeIDs(&cp, "m/")
	if cp.ID != "m/body" || cp.Children[0].ID != "" || cp.Children[1].ID != "m/p" || cp.Children[1].Children[0].ID != "m/in" {
		t.Fatalf("prefixed tree = %+v", cp)
	}
	if src.ID != "body" || src.Children[1].ID != "p" || src.Children[1].Children[0].ID != "in" {
		t.Fatalf("source tree was changed: %+v", src)
	}
}
