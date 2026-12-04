package bindings

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/widgets/tree"
)

var ansiRE = regexp.MustCompile(`\x1b\[[0-9;:]*[A-Za-z]`)

func stripANSI(s string) string { return ansiRE.ReplaceAllString(s, "") }

func helpFixture(t *testing.T, opts HelpOptions) *Help {
	t.Helper()
	modes := []core.Mode{{Name: "global", Label: "Everywhere"}, {Name: "normal", Base: "global", Label: "Normal mode"}}
	bs := []core.Binding{
		bind("", "global", "s", "app.search"),
		bind("", "global", "?", "help.open"),
		bind("", "normal", "x", "ui.picker.open"),
		bind("trait.nav", "", "j", "motion.down"),
		bind("trait.nav", "", "down", "motion.down"),
		bind("task", "normal", "s", "record.star"),
		bind("task", "normal", "d", "record.delete"),
	}
	km, err := core.NewKeymap(modes, bs)
	if err != nil {
		t.Fatal(err)
	}
	q := core.KeyQuery{Mode: "normal", Chain: []core.ContextFrame{
		{Scope: "task", Subject: &core.Ref{Kind: "task", ID: "1"}, Label: "Fix the bug"},
		{Scope: "trait.nav"},
		{Scope: "app"},
	}}
	return NewHelp(km, []HelpSource{{Query: q}}, DefaultHelpLabels(), opts)
}

func sectionTitles(h *Help) []string {
	var out []string
	for _, n := range h.Tree.Nodes {
		out = append(out, n.Label)
	}
	return out
}

func leaves(ns []tree.Node) []tree.Node {
	var out []tree.Node
	for _, n := range ns {
		if len(n.Children) == 0 {
			out = append(out, n)
		}
		out = append(out, leaves(n.Children)...)
	}
	return out
}

// Sections follow the resolver's chain, most specific first; rows group by
// verb prefix; a verb with two keys is one row; an overridden row is listed
// and says what overrides it.
func TestHelpOutlineFollowsTheChain(t *testing.T) {
	h := helpFixture(t, DefaultHelpOptions())
	want := []string{"This task", "Moving in a list", "Normal mode", "Everywhere"}
	if got := sectionTitles(h); !slices.Equal(got, want) {
		t.Fatalf("sections %q, want %q", got, want)
	}
	if g := h.Tree.Nodes[0].Children; len(g) != 1 || g[0].Label != "record.*" || len(g[0].Children) != 2 {
		t.Fatalf("task section groups %+v", g)
	}
	var motion, search []HelpEntry
	for _, n := range leaves(h.Tree.Nodes) {
		e, ok := h.Entry(n.ID)
		if !ok {
			continue
		}
		switch e.Binding.Command {
		case "motion.down":
			motion = append(motion, e)
		case "app.search":
			search = append(search, e)
		}
	}
	if len(motion) != 1 || !slices.Equal(motion[0].Keys, []string{"j", "down"}) {
		t.Errorf("motion.down rows %+v, want one row with j down", motion)
	}
	if len(search) != 1 || !search[0].Overridden || !strings.Contains(search[0].OverBy, "record.star · This task") {
		t.Errorf("app.search rows %+v, want overridden by record.star", search)
	}
	if e, ok := h.Focused(); !ok || e.Binding.Command != "record.delete" {
		t.Errorf("cursor starts on %+v, want the first row of the first section", e)
	}
}

// Each setting value changes grouping or order inside the one outline.
func TestHelpOutlineSettings(t *testing.T) {
	off := DefaultHelpOptions()
	off.GroupByVerb = false
	if h := helpFixture(t, off); len(h.Tree.Nodes[0].Children) != 2 || len(h.Tree.Nodes[0].Children[0].Children) != 0 {
		t.Errorf("groupByVerb off: section children %+v, want two rows", h.Tree.Nodes[0].Children)
	}
	general := DefaultHelpOptions()
	general.Order = HelpOrderGeneralFirst
	if got := sectionTitles(helpFixture(t, general)); got[0] != "Everywhere" || got[len(got)-1] != "This task" {
		t.Errorf("general-first sections %q", got)
	}
	hide := DefaultHelpOptions()
	hide.ShowOverridden = false
	for _, n := range leaves(helpFixture(t, hide).Tree.Nodes) {
		if strings.Contains(n.Label, "overridden") {
			t.Errorf("showOverridden off lists %q", n.Label)
		}
	}
}

// "/" narrows across sections with field clauses and the cursor lands on a
// match.
func TestHelpOutlineFilter(t *testing.T) {
	h := helpFixture(t, DefaultHelpOptions())
	for query, verb := range map[string]string{"section:everywhere": "app.search", "group:ui.picker": "ui.picker.open", "verb:help": "help.open", "status:overridden": "app.search", "key:down": "motion.down"} {
		if !h.Tree.Filter(query, "") {
			t.Errorf("%s: nothing left", query)
			continue
		}
		if e, ok := h.Focused(); !ok || e.Binding.Command != verb {
			t.Errorf("%s: cursor on %+v, want %s", query, e, verb)
		}
	}
}
