package ui

import (
	"encoding/json"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/layout"
)

func overrideFixture() ViewNode {
	return ViewNode{ID: "root", Kind: KindVStack, CacheKey: 11, Children: []ViewNode{
		{ID: "list", Kind: KindTable, Focusable: true, CacheKey: 22, Facts: map[string]any{"atBottom": false},
			Props: map[string]any{"scrollOff": 3, "rows": []any{
				map[string]any{"id": "a", "title": "Alpha"},
				map[string]any{"id": "b", "title": "Beta"},
			}}},
		{ID: "side", Kind: KindPanel, CacheKey: 33, Children: []ViewNode{
			{ID: "note", Kind: KindText, Props: map[string]any{"text": "hi"}},
		}},
		{Kind: KindText, Ref: &core.Ref{Kind: "task", ID: "T-1"}, Props: map[string]any{"text": "anon"}},
	}}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestOverrideSetsAndUnsetsAnyPath(t *testing.T) {
	in := overrideFixture()
	before := mustJSON(t, in)
	rules := []OverrideRule{
		{ID: "list", Source: "tweak:a", Set: map[string]any{
			"facts.atBottom":       true,
			"props.scrollOff":      0,
			"props.rows.1.title":   "Beta!",
			"box.fixedW":           20,
			"traits":               []any{"nav"},
			"props.new\\.dotted":   "x",
			"props.rows.2":         map[string]any{"id": "c", "title": "Gamma"},
			"props.nested.deep.on": true,
		}, Unset: []string{"props.rows.0"}},
		{When: `node.kind == "text" && node.ref.id == "T-1"`, Source: "tweak:b", Set: map[string]any{"kind": "markdown"}},
		{ID: "side", Source: "tweak:c", Set: map[string]any{"children": []any{map[string]any{"kind": "text", "id": "only"}}}},
	}
	out, prov := ApplyOverrides(in, rules, nil)
	if mustJSON(t, in) != before {
		t.Fatal("ApplyOverrides mutated its input tree")
	}
	list := out.Find("list")
	if list.Facts["atBottom"] != true || list.Box.FixedW != 20 || !reflect.DeepEqual(list.Traits, []string{"nav"}) {
		t.Errorf("list = facts %v box %+v traits %v", list.Facts, list.Box, list.Traits)
	}
	if v, _ := list.propInt("scrollOff"); v != 0 || list.propString("new.dotted") != "x" {
		t.Errorf("list props = %v", list.Props)
	}
	rows := toSlice(list.Props["rows"])
	if len(rows) != 2 || rows[0].(map[string]any)["title"] != "Beta!" || rows[1].(map[string]any)["title"] != "Gamma" {
		t.Errorf("rows = %v, want Beta! then Gamma (row 0 unset after the appends)", rows)
	}
	if side := out.Find("side"); len(side.Children) != 1 || side.Children[0].ID != "only" {
		t.Errorf("side children = %+v, want the set children", side.Children)
	}
	if got := prov["list"]["props.rows.1.title"]; got != "tweak:a" {
		t.Errorf("provenance of list rows.1.title = %q", got)
	}
	if got := prov["side"]["children"]; got != "tweak:c" {
		t.Errorf("provenance of side children = %q", got)
	}
	// A node with no ID is recorded by its synthetic path ID.
	if out.Children[2].Kind != KindMarkdown {
		t.Errorf("anonymous node kind = %q, want markdown", out.Children[2].Kind)
	}
	if got := prov["~/2"]["kind"]; got != "tweak:b" {
		t.Errorf("provenance by path ID = %v", prov)
	}
}

func TestOverrideMatchesSyntheticPathIDs(t *testing.T) {
	out, _ := ApplyOverrides(overrideFixture(), []OverrideRule{{ID: "~/2", Set: map[string]any{"title": "named"}}}, nil)
	if got := out.Children[2].Title; got != "named" {
		t.Fatalf("title = %q, want the rule by path ID applied", got)
	}
}

func TestOverrideEnvAndWhen(t *testing.T) {
	rules := []OverrideRule{{When: `page == "work" && "nav" in node.traits`, Set: map[string]any{"title": "T"}}}
	out, _ := ApplyOverrides(overrideFixture(), rules, map[string]any{"page": "work"})
	if out.Find("list").Title != "T" {
		t.Error("a when rule over env and effective traits did not apply")
	}
	out, _ = ApplyOverrides(overrideFixture(), rules, map[string]any{"page": "home"})
	if out.Find("list").Title != "" {
		t.Error("a when rule applied with a false env")
	}
	if _, err := CompileOverrides([]OverrideRule{{When: "(("}}); err == nil {
		t.Error("a bad when compiled")
	}
}

func TestOverrideMovesNodes(t *testing.T) {
	zero := 0
	in := overrideFixture()
	out, prov := ApplyOverrides(in, []OverrideRule{{ID: "note", Parent: "root", Index: &zero, Source: "s"}}, nil)
	if out.Children[0].ID != "note" || len(out.Find("side").Children) != 0 {
		t.Fatalf("note was not moved to root[0]: %s", mustJSON(t, out))
	}
	if prov["note"]["parent"] != "s" || prov["note"]["index"] != "s" {
		t.Errorf("move provenance = %v", prov["note"])
	}
	if len(in.Children) != 3 || len(in.Children[1].Children) != 1 {
		t.Error("the move mutated the input tree")
	}
	// A move into the node's own subtree, or to a missing parent, does nothing.
	for _, parent := range []string{"note", "nowhere"} {
		got, _ := ApplyOverrides(in, []OverrideRule{{ID: "side", Parent: parent}}, nil)
		if mustJSON(t, got) != mustJSON(t, in) {
			t.Errorf("move of side under %q changed the tree", parent)
		}
	}
}

func TestOverrideCacheKeys(t *testing.T) {
	in := overrideFixture()
	out, _ := ApplyOverrides(in, []OverrideRule{{ID: "note", Set: map[string]any{"props.text": "changed"}}}, nil)
	if out.CacheKey == in.CacheKey || out.Find("side").CacheKey == in.Find("side").CacheKey {
		t.Error("keyed ancestors of a changed node kept their CacheKey")
	}
	if out.Find("list").CacheKey != in.Find("list").CacheKey {
		t.Error("an untouched sibling's CacheKey changed")
	}
	o, _ := CompileOverrides(nil)
	if same, _ := o.Apply(in, nil); mustJSON(t, same) != mustJSON(t, in) {
		t.Error("no rules changed the tree")
	}
}

// TestOverrideRedrawsCachedSubtree renders a keyed subtree, then the same
// tree with a rule changing a node inside it: the frame must change.
func TestOverrideRedrawsCachedSubtree(t *testing.T) {
	tree := ViewNode{Kind: KindVStack, Children: []ViewNode{
		{Kind: KindCard, ID: "c1", CacheKey: 7, Box: layout.Constraints{Flex: 1}, Title: "cached",
			Children: []ViewNode{{ID: "body", Kind: KindText, Props: map[string]any{"text": "before"}}}},
	}}
	r := NewRenderer(0)
	th := DefaultDarkTheme()
	first, _ := r.Render(tree, th, "", 30, 8)
	tweaked, _ := ApplyOverrides(tree, []OverrideRule{{ID: "body", Set: map[string]any{"props.text": "after"}}}, nil)
	second, _ := r.Render(tweaked, th, "", 30, 8)
	if first.ANSI == second.ANSI || !strings.Contains(second.ANSI, "after") {
		t.Fatal("the cached subtree was not redrawn after an override")
	}
}

func bigOverrideTree() ViewNode {
	rows := make([]any, 100_000)
	for i := range rows {
		rows[i] = map[string]any{"id": strconv.Itoa(i), "title": "row " + strconv.Itoa(i)}
	}
	kids := make([]ViewNode, 2000)
	for i := range kids {
		kids[i] = ViewNode{ID: "n" + strconv.Itoa(i), Kind: KindText, CacheKey: uint64(i + 1), Props: map[string]any{"text": "x"}}
	}
	return ViewNode{ID: "root", Kind: KindVStack, CacheKey: 1, Children: []ViewNode{
		{ID: "big", Kind: KindTable, Focusable: true, Props: map[string]any{"rows": rows}},
		{ID: "many", Kind: KindVStack, Children: kids},
	}}
}

// BenchmarkOverrides runs on the largest fixture (a 100k-row table beside
// 2000 keyed nodes): an ID rule, a when rule tested on every node, and a
// rule that edits one row of the 100k-row table.
func BenchmarkOverrides(b *testing.B) {
	tree := bigOverrideTree()
	cases := map[string][]OverrideRule{
		"id":       {{ID: "n1500", Set: map[string]any{"title": "x"}}},
		"when":     {{When: `node.kind == "text" && node.id == "n1500"`, Set: map[string]any{"title": "x"}}},
		"bigTable": {{ID: "big", Set: map[string]any{"props.rows.41.title": "x"}}},
	}
	for name, rules := range cases {
		o, err := CompileOverrides(rules)
		if err != nil {
			b.Fatal(err)
		}
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				o.Apply(tree, nil)
			}
		})
	}
}

// TestOverrideMoveUnderShiftedSibling moves a node under a later sibling
// named by its synthetic path ID: the removal must not retarget the move.
func TestOverrideMoveUnderShiftedSibling(t *testing.T) {
	in := ViewNode{Kind: KindVStack, Children: []ViewNode{
		{ID: "a", Kind: KindText},
		{Kind: KindVStack},
		{Kind: KindVStack, Title: "target"},
	}}
	out, _ := ApplyOverrides(in, []OverrideRule{{ID: "a", Parent: "~/2"}}, nil)
	if len(out.Children) != 2 || out.Children[1].Title != "target" || len(out.Children[1].Children) != 1 {
		t.Fatalf("moved into the wrong node: %s", mustJSON(t, out))
	}
}
