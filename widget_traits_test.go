package ochazuke_deps_test

import (
	"fmt"
	"testing"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/traits"
	"ofam.dev/ochazuke/ui"
	"ofam.dev/ochazuke/widgets/bindings"
	"ofam.dev/ochazuke/widgets/diff"
	"ofam.dev/ochazuke/widgets/form"
	"ofam.dev/ochazuke/widgets/markdown"
	"ofam.dev/ochazuke/widgets/palette"
	"ofam.dev/ochazuke/widgets/picker"
	"ofam.dev/ochazuke/widgets/table"
	"ofam.dev/ochazuke/widgets/tree"
)

// widgetTraitsPending lists the list widgets known to miss a trait
// declaration. TestWidgetTraits fails when a pending widget starts to pass, so
// the map can only shrink (same pattern as legacyLineCeilings).
var widgetTraitsPending = map[string]string{}

type viewer interface{ View(id string) ui.ViewNode }

// widgetFixtures builds each list widget with sample data; the widget itself
// is checked for traits.Filterable.
func widgetFixtures() map[string]viewer {
	var nodes []tree.Node
	var rows []table.Row
	var items []picker.Item
	var specs []core.ParamSpec
	var entries []palette.Entry
	var cmds []core.CommandSpec
	for i := range 20 {
		name := fmt.Sprintf("item%02d", i)
		nodes = append(nodes, tree.Node{ID: name, Label: name})
		rows = append(rows, table.Row{ID: name, Cells: map[string]any{"name": name}})
		items = append(items, picker.Item{ID: name, Title: name})
		specs = append(specs, core.ParamSpec{Name: name, Type: core.ParamString})
		spec := core.CommandSpec{ID: "cmd." + name, Description: name}
		cmds = append(cmds, spec)
		entries = append(entries, palette.Entry{Spec: spec, Item: picker.Item{ID: spec.ID, Title: name}})
	}
	doc := diff.Document{Title: "d", Sections: []diff.Section{{ID: "s", Title: "file", Hunks: []diff.Hunk{{
		Header: "@@ -1,2 +1,2 @@", OldStart: 1, OldCount: 2, NewStart: 1, NewCount: 2,
		Lines: []diff.Line{{OldNum: 1, NewNum: 1, Text: "a"}, {OldNum: 2, NewNum: 2, Text: "b"}},
	}}}}}
	md := "# Title\n\n"
	for i := range 40 {
		md += fmt.Sprintf("line %d\n\n", i)
	}
	return map[string]viewer{
		"tree":     tree.New(nodes),
		"table":    table.New([]table.Column{{Key: "name", Title: "name"}}, rows),
		"picker":   picker.New("p", items),
		"form":     filterableForm(specs),
		"markdown": markdown.New("m", md),
		"diff":     diff.New(doc),
		"palette":  palette.New("pal", entries),
		"bindings": bindings.New([]core.Mode{{Name: "normal"}}, []core.Binding{{Scope: "", Mode: "normal", Keys: []string{"j"}, Command: "motion.down"}}, cmds...),
	}
}

// filterableForm is a form configured with a filter: a form declares
// traits.TraitFilter only when its FilterSpec is set.
func filterableForm(specs []core.ParamSpec) *form.Model {
	f := form.New("f", specs, nil)
	f.FilterSpec = &ui.FilterSpec{}
	return f
}

// scrollNode returns the first node (depth first) that declares TraitScroll.
func scrollNode(n ui.ViewNode) (ui.ViewNode, bool) {
	for _, t := range n.Traits {
		if t == traits.TraitScroll {
			return n, true
		}
	}
	for _, c := range n.Children {
		if got, ok := scrollNode(c); ok {
			return got, true
		}
	}
	return ui.ViewNode{}, false
}

func hasTrait(n ui.ViewNode, trait string) bool {
	for _, t := range n.Traits {
		if t == trait {
			return true
		}
	}
	return false
}

// widgetTraitProblems lists what the widget's View fails to declare.
func widgetTraitProblems(w viewer) []string {
	var out []string
	n, ok := scrollNode(w.View("w"))
	if !ok {
		return []string{"no node declares traits.TraitScroll"}
	}
	if _, filterable := w.(traits.Filterable); filterable && !hasTrait(n, traits.TraitFilter) {
		out = append(out, "implements traits.Filterable but the scroll node does not declare traits.TraitFilter")
	}
	for _, fact := range []string{"atTop", "atBottom", "empty"} {
		if _, ok := n.Facts[fact]; !ok {
			out = append(out, "missing fact "+fact)
		}
	}
	return out
}

func TestWidgetTraits(t *testing.T) {
	fixtures := widgetFixtures()
	for name := range widgetTraitsPending {
		if _, ok := fixtures[name]; !ok {
			t.Errorf("pending widget %q has no fixture", name)
		}
	}
	for name, w := range fixtures {
		problems := widgetTraitProblems(w)
		why, pending := widgetTraitsPending[name]
		switch {
		case pending && len(problems) == 0:
			t.Errorf("%s now passes: remove it from widgetTraitsPending (%s)", name, why)
		case pending:
			t.Logf("pending %s: %v", name, problems)
		case len(problems) > 0:
			t.Errorf("%s: %v", name, problems)
		}
	}
}

// TestWidgetsAreViewportConfigurable: a host sets every list widget's scroll
// margin and height through one interface.
func TestWidgetsAreViewportConfigurable(t *testing.T) {
	for name, w := range widgetFixtures() {
		if _, ok := w.(traits.ViewportConfigurable); !ok {
			t.Errorf("%s does not implement traits.ViewportConfigurable", name)
		}
	}
}

type configurableViewer interface {
	viewer
	traits.ViewportConfigurable
}

// TestViewportConfigReachesCachedViews: table and tree cache their projected
// view (widgets/table/cache.go, widgets/tree/cache.go). A margin or height set
// after a View must reach the next View exactly as if it had been set before
// the first one (same offset, same CacheKey), and change the CacheKey of the
// view drawn before it.
func TestViewportConfigReachesCachedViews(t *testing.T) {
	var nodes []tree.Node
	var rows []table.Row
	for i := range 40 {
		name := fmt.Sprintf("item%02d", i)
		nodes = append(nodes, tree.Node{ID: name, Label: name})
		rows = append(rows, table.Row{ID: name, Cells: map[string]any{"name": name}})
	}
	build := map[string]func() configurableViewer{
		"table": func() configurableViewer {
			m := table.New([]table.Column{{Key: "name", Title: "name"}}, rows)
			m.SelectedIdx = 20
			return m
		},
		"tree": func() configurableViewer {
			m := tree.New(nodes)
			m.SelectedID = "item20"
			return m
		},
	}
	for name, mk := range build {
		warm := mk()
		before := warm.View("w")
		warm.SetViewportHeight(8)
		warm.SetScrollOff(3)
		after := warm.View("w")
		fresh := mk()
		fresh.SetViewportHeight(8)
		fresh.SetScrollOff(3)
		want := fresh.View("w")
		if after.Props["offset"] != want.Props["offset"] || after.CacheKey != want.CacheKey {
			t.Errorf("%s: set after a cached View: offset %v key %x; set before the first View: offset %v key %x",
				name, after.Props["offset"], after.CacheKey, want.Props["offset"], want.CacheKey)
		}
		if after.CacheKey == before.CacheKey {
			t.Errorf("%s: CacheKey unchanged by SetViewportHeight/SetScrollOff (offset %v -> %v)",
				name, before.Props["offset"], after.Props["offset"])
		}
	}
}
