package ochazuke_deps_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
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

// --- trait contract (traits.Navigable) -------------------------------------

// traitContractPending lists "<widget> <command>" pairs a widget's node
// declares (through a trait) but the widget does not handle yet, each with
// its reason. TestTraitContract fails when a pending pair passes, so the map
// can only shrink. Only form-specific gaps, for lane U5.
var traitContractPending = map[string]string{
	"form motion.scroll.down": "the form keeps no drawn offset (ui/draw_form.go owns it), so ctrl+e has nothing to move (lane U5: form offset)",
	"form motion.scroll.up":   "the form keeps no drawn offset (ui/draw_form.go owns it), so ctrl+y has nothing to move (lane U5: form offset)",
}

// traitRowsOutsideContract are trait rows (by keys) the motion contract does
// not ask a widget to handle, each with the reason.
var traitRowsOutsideContract = map[string]string{
	"] ]":   "[ and ] are reserved for page.prev/page.next (hub family rule, 2026-12-03); the row stays for consumers that install it",
	"[ [":   "[ and ] are reserved for page.prev/page.next (hub family rule, 2026-12-03); the row stays for consumers that install it",
	"] s":   "[ and ] are reserved for page.prev/page.next (hub family rule, 2026-12-03); the row stays for consumers that install it",
	"[ s":   "[ and ] are reserved for page.prev/page.next (hub family rule, 2026-12-03); the row stays for consumers that install it",
	"v i p": "selects a text object (a selection, not a cursor motion)",
	"v i s": "selects a text object (a selection, not a cursor motion)",
}

// contractTraits are the traits whose motion rows a Navigable handles.
var contractTraits = []string{traits.TraitNav, traits.TraitScroll, traits.TraitMotion}

// traitContractCommands returns the motion commands of trait: each default
// row's command and args, plus the core standard motion bound to the same
// key (core.MotionSpecs: `}` is motion.block.next).
func traitContractCommands(trait string) []core.Command {
	var out []core.Command
	add := func(c core.Command) {
		if !slices.ContainsFunc(out, func(o core.Command) bool { return o.ID == c.ID && o.Arg("object") == c.Arg("object") }) {
			out = append(out, c)
		}
	}
	for _, row := range traits.TraitBindingRows()[trait] {
		key := strings.Join(row.Keys, " ")
		if _, outside := traitRowsOutsideContract[key]; outside || !strings.HasPrefix(row.Command, "motion.") {
			continue
		}
		add(core.Command{ID: row.Command, Args: row.Args})
		for _, s := range core.MotionSpecs() {
			if s.Meta["keys"] == key {
				add(core.Command{ID: s.ID})
			}
		}
	}
	return out
}

// declaredTraits is the union of the EffectiveTraits of every node of v.
func declaredTraits(v ui.ViewNode) []string {
	out := v.EffectiveTraits()
	for _, c := range v.Children {
		for _, t := range declaredTraits(c) {
			if !slices.Contains(out, t) {
				out = append(out, t)
			}
		}
	}
	return out
}

// factTrue reports whether some node of v has fact key set to true.
func factTrue(v ui.ViewNode, key string) bool {
	if v.Facts[key] == true {
		return true
	}
	return slices.ContainsFunc(v.Children, func(c ui.ViewNode) bool { return factTrue(c, key) })
}

// edgeFacts are the facts that make a handled motion that moved nothing
// truthful: it was at that edge (or, for a scroll, nothing scrolls).
func edgeFacts(c core.Command) []string {
	down := strings.Contains(c.ID, "down") || strings.HasSuffix(c.ID, "bottom") || strings.HasSuffix(c.ID, "next")
	switch {
	case strings.Contains(c.ID, "object") || strings.Contains(c.ID, "block"):
		kind := cases(c.Arg("object"), "block")
		if down {
			return []string{"atLast" + kind}
		}
		return []string{"atFirst" + kind}
	case down:
		return []string{"atBottom"}
	default:
		return []string{"atTop"}
	}
}

func cases(s, fallback string) string {
	if s == "" {
		s = fallback
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// viaHandleCommand sends cmd through the widget's own HandleCommand.
func viaHandleCommand(w viewer, cmd core.Command) bool {
	switch m := w.(type) {
	case *tree.Model:
		return m.HandleCommand(cmd)
	case *table.Model:
		return m.HandleCommand(cmd)
	case *diff.Model:
		return m.HandleCommand(cmd)
	case *bindings.Model:
		return m.HandleCommand(cmd)
	case *picker.Model:
		_, ok := m.HandleCommand(cmd)
		return ok
	case *form.Model:
		_, ok := m.HandleCommand(cmd)
		return ok
	case *markdown.Model:
		_, ok := m.HandleCommand(cmd)
		return ok
	case *palette.Model:
		_, ok := m.HandleCommand(cmd)
		return ok
	}
	return false
}

func viewJSON(w viewer) string {
	b, _ := json.Marshal(w.View("w"))
	return string(b)
}

// startMid moves a fresh widget's cursor away from both ends and past the
// first page, so the view is scrolled (the 20-item fixtures; short ones stop
// at their end and report it).
func startMid(w viewer) {
	w.(traits.Navigable).HandleMotion(core.Command{ID: "motion.down", Count: 12})
}

// contractProblem runs cmd on fresh fixture name and returns what failed, or
// "". The command must be handled; it must change the view, or the widget
// must report the edge it is at; and HandleCommand must do exactly what
// HandleMotion did.
func contractProblem(name string, cmd core.Command) string {
	w := widgetFixtures()[name]
	startMid(w)
	before := viewJSON(w)
	if !w.(traits.Navigable).HandleMotion(cmd) {
		return "HandleMotion does not handle it"
	}
	after := viewJSON(w)
	if after == before {
		v := w.View("w")
		edge := slices.ContainsFunc(edgeFacts(cmd), func(f string) bool { return factTrue(v, f) })
		if strings.HasPrefix(cmd.ID, "motion.scroll.") && !factTrue(v, "scrollable") {
			edge = true
		}
		if !edge {
			return fmt.Sprintf("handled but nothing moved and no edge fact %v is true", edgeFacts(cmd))
		}
	}
	twin := widgetFixtures()[name]
	startMid(twin)
	if !viaHandleCommand(twin, cmd) || viewJSON(twin) != after {
		return "HandleCommand does not route through HandleMotion (different result)"
	}
	return ""
}

// TestTraitContract: every widget implements traits.Navigable, and for every
// motion trait its view declares, every motion command of that trait's rows
// is handled (it moves the widget or the widget reports the edge it is at),
// through HandleCommand as well. A widget that declares traits.TraitFilter
// implements traits.Filterable. The pending list holds form gaps for U5.
func TestTraitContract(t *testing.T) {
	seen := map[string]bool{}
	for name, w := range widgetFixtures() {
		if _, ok := w.(traits.Navigable); !ok {
			t.Errorf("%s does not implement traits.Navigable", name)
			continue
		}
		declared := declaredTraits(w.View("w"))
		if _, ok := w.(traits.Filterable); slices.Contains(declared, traits.TraitFilter) && !ok {
			t.Errorf("%s declares traits.TraitFilter but does not implement traits.Filterable", name)
		}
		for _, tr := range contractTraits {
			if !slices.Contains(declared, tr) {
				continue
			}
			for _, cmd := range traitContractCommands(tr) {
				key := name + " " + cmd.ID
				if o := cmd.Arg("object"); o != "" {
					key += " " + o
				}
				seen[key] = true
				msg := contractProblem(name, cmd)
				why, pending := traitContractPending[key]
				switch {
				case pending && msg == "":
					t.Errorf("%s now passes: remove it from traitContractPending (%s)", key, why)
				case pending:
					t.Logf("pending %s: %s (%s)", key, msg, why)
				case msg != "":
					t.Errorf("%s (trait %s): %s", key, tr, msg)
				}
			}
		}
	}
	for key := range traitContractPending {
		if !seen[key] {
			t.Errorf("pending %q is not a declared command of any fixture", key)
		}
	}
}
