package form

import (
	"testing"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/traits"
	"ofam.dev/ochazuke/ui"
)

// sectionsForm is a grouped form of five fields in two named sections, one
// field left to the other section.
func sectionsForm() *Model {
	m := New("T", []core.ParamSpec{
		{Name: "ui.theme", Type: core.ParamString, Default: "dark"},
		{Name: "ui.palette.wrap", Type: core.ParamBool},
		{Name: "db.path", Type: core.ParamString, Default: "x"},
		{Name: "db.size", Type: core.ParamInt, Default: 3},
		{Name: "loose", Type: core.ParamString, Default: "z"},
	}, map[string]any{"ui.theme": "light", "db.path": "x", "db.size": "3", "loose": "z"})
	m.GroupBy = GroupPrefixFull
	m.Sections = []Section{{ID: "look", Title: "Look", Fields: []string{"ui.theme", "ui.palette.wrap"}}, {ID: "data", Title: "Data", Fields: []string{"db.path", "db.size"}}}
	m.SectionWidth = 0.3
	m.FilterSpec = &ui.FilterSpec{}
	return m
}

func sectionRows(t *testing.T, n ui.ViewNode) []any {
	t.Helper()
	if n.Kind != ui.KindSplit || len(n.Children) != 2 || n.Children[0].ID != "f"+SectionsNodeSuffix || n.Children[1].ID != "f" {
		t.Fatalf("paned view = %s %d children, want a split of the section list and the form", n.Kind, len(n.Children))
	}
	return n.Children[0].Props["rows"].([]any)
}

func TestSectionWidthListsSectionsAndFollowsTheCursor(t *testing.T) {
	m := sectionsForm()
	rows := sectionRows(t, m.View("f"))
	want := [][]any{{"Look", "2", "•"}, {"Data", "2", ""}, {"Other", "1", ""}}
	for i, w := range want {
		got := rows[i].([]any)
		if got[0] != w[0] || got[1] != w[1] || got[2] != w[2] {
			t.Errorf("row %d = %v, want %v", i, got, w)
		}
	}
	if m.ActiveFieldName() != "ui.theme" && m.ActiveFieldName() != "" {
		t.Errorf("active = %q, want a Look field", m.ActiveFieldName())
	}
	// esc (focus.prev) moves to the list; j selects Data and the fields follow.
	m.HandleCommand(core.Command{ID: core.CmdFocusPrev})
	if !m.OnSections() || m.FocusNodeID("f") != "f"+SectionsNodeSuffix {
		t.Fatal("focus.prev did not focus the section list")
	}
	m.HandleCommand(core.Command{ID: "motion.down"})
	if m.SelectedSection() != "data" {
		t.Fatalf("selected = %q, want data", m.SelectedSection())
	}
	fields := m.View("f").Children[1].Props["fields"].([]core.ParamSpec)
	if len(fields) != 2 || fields[0].Name != "db.path" {
		t.Errorf("right pane = %v, want the Data fields", fields)
	}
	// A field command on the list changes nothing; focus.next enters the fields.
	m.HandleCommand(core.Command{ID: CmdToggle})
	m.HandleCommand(core.Command{ID: core.CmdFocusNext})
	if m.OnSections() || m.ActiveFieldName() != "db.path" {
		t.Errorf("after focus.next: onSections=%v active=%q, want db.path", m.OnSections(), m.ActiveFieldName())
	}
	// j at the last field spills into the next section.
	m.HandleCommand(core.Command{ID: "motion.bottom"})
	m.HandleCommand(core.Command{ID: "motion.down"})
	if m.SelectedSection() != otherSectionID {
		t.Errorf("j at the end of Data selected %q, want the other section", m.SelectedSection())
	}
}

func TestSectionWidthFilterSearchesEverySectionAndFocusField(t *testing.T) {
	m := sectionsForm()
	m.Filter("size", traits.MatchSubstring)
	rows := sectionRows(t, m.View("f"))
	if len(rows) != 1 || rows[0].([]any)[0] != "Data" || m.SelectedSection() != "data" || m.ActiveFieldName() != "db.size" {
		t.Errorf("filter size: rows %v selected %q active %q, want Data alone with db.size", rows, m.SelectedSection(), m.ActiveFieldName())
	}
	m.Filter("look", traits.MatchSubstring) // the section title matches
	if m.SelectedSection() != "look" || len(m.shownIndices()) != 2 {
		t.Errorf("filter look: selected %q shown %d, want the two Look fields", m.SelectedSection(), len(m.shownIndices()))
	}
	m.Filter("", "")
	if !m.FocusField("loose") || m.SelectedSection() != otherSectionID || m.OnSections() {
		t.Errorf("FocusField(loose): selected %q, want the other section with the fields focused", m.SelectedSection())
	}
	m.SectionWidth = 0
	if n := m.View("f"); n.Kind != ui.KindForm || len(m.shownIndices()) != 5 {
		t.Errorf("SectionWidth 0 draws %s with %d fields, want the whole form", n.Kind, len(m.shownIndices()))
	}
}
