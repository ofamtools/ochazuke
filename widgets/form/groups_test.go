package form

import (
	"regexp"
	"strings"
	"testing"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/traits"
	"ofam.dev/ochazuke/ui"
)

var ansiRe = regexp.MustCompile(`\x1b\[[0-9;:]*m`)

// drawLines renders the form compact at 40x20 and returns its plain lines,
// trailing blanks trimmed.
func drawLines(m *Model) []string {
	th := ui.DefaultDarkTheme()
	th.Density = ui.DensityCompact
	fr, _ := ui.Render(m.View("f"), th, "f", 40, 20)
	var out []string
	for _, l := range strings.Split(ansiRe.ReplaceAllString(fr.ANSI, ""), "\n") {
		out = append(out, strings.TrimRight(l, " "))
	}
	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	return out
}

func wantLines(t *testing.T, step string, got []string, want ...string) {
	t.Helper()
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("%s:\n%s\nwant:\n%s", step, strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestGroupByPrefixDrawsFoldsAndFilters(t *testing.T) {
	m := New("T", []core.ParamSpec{
		{Name: "a.x", Type: core.ParamString},
		{Name: "b.y", Type: core.ParamString},
		{Name: "a.z", Type: core.ParamString},
		{Name: "c", Type: core.ParamString},
	}, map[string]any{"a.x": "1", "b.y": "2", "a.z": "3", "c": "4"})
	flat := drawLines(m)
	m.GroupBy = GroupPrefix

	// Headers are nav rows; groups keep first-appearance order, one blank line
	// before every group except the first.
	wantLines(t, "grouped", drawLines(m),
		"▸ ▾ a (2)",
		"  a.x   1",
		"  a.z   3",
		"",
		"  ▾ b (1)",
		"  b.y   2",
		"",
		"  ▾ c (1)",
		"  c     4",
		"  ⏎ submit",
	)
	n := m.View("f")
	if n.Facts["onGroup"] != true || n.Facts["folded"] != false || n.Traits[len(n.Traits)-1] != traits.TraitFold {
		t.Errorf("header facts %v traits %v", n.Facts, n.Traits)
	}

	// Fold the header under the cursor: its fields hide, the header stays.
	m.HandleCommand(core.Command{ID: CmdFoldToggle})
	if f := m.View("f").Facts; f["folded"] != true || f["foldCount"] != 1 {
		t.Errorf("folded facts %v", f)
	}
	wantLines(t, "a folded", drawLines(m)[:3], "▸ ▸ a (2)", "", "  ▾ b (1)")

	// Closing from a field folds its group and moves to the header; open-all
	// keeps the cursor on that header.
	m.Down()
	m.Down()
	if m.ActiveFieldName() != "b.y" {
		t.Fatalf("active %q, want b.y", m.ActiveFieldName())
	}
	m.HandleCommand(core.Command{ID: CmdFoldClose})
	m.HandleCommand(core.Command{ID: CmdFoldOpenAll})
	if row, _ := m.activeRow(); row.Kind != rowGroup || row.Group != "b" {
		t.Errorf("active row %+v, want header b", row)
	}

	// While filtering, groups with no match hide and counts follow the match;
	// the active header b is filtered away, so the cursor clamps to a.x.
	m.Filter("x", "")
	wantLines(t, "filtered", drawLines(m), "  ▾ a (1)", "▸ a.x   1", "  ⏎ submit")
	m.Filter("", "")

	m.GroupBy = GroupFlat
	m.Top()
	if _, ok := m.HandleCommand(core.Command{ID: CmdFoldToggle}); ok {
		t.Error("a flat form leaves fold commands unhandled")
	}
	wantLines(t, "flat again", drawLines(m), flat...)
}
