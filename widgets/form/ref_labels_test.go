package form

import (
	"strings"
	"testing"

	"ofam.dev/ochazuke/core"
)

// A ref field draws its record's label, with its text muted after it while
// RefIDs is set; the field being typed into shows its text; a pasted bare
// id still reads back as a ref; and "/" finds the field by its label.
func TestRefFieldLabels(t *testing.T) {
	specs := []core.ParamSpec{
		{Name: "parent", Type: core.ParamRef, RefKinds: []string{"task"}},
		{Name: "links", Type: core.ParamRef, Repeatable: true},
	}
	names := map[core.Ref]string{{Kind: "task", ID: "t1"}: "Write the plan", {Kind: "note", ID: "n1"}: "Meeting notes"}
	m := New("Edit", specs, map[string]any{"parent": core.Ref{Kind: "task", ID: "t1"}, "links": []string{"note:n1", "doc:gone"}})
	m.RefLabel = func(r core.Ref) string { return names[r] }

	drawn := strings.Join(drawLines(m), "\n")
	for _, want := range []string{"parent   Write the plan", "Meeting notes", "doc:gone"} {
		if !strings.Contains(drawn, want) {
			t.Errorf("labels off-ids: frame lacks %q:\n%s", want, drawn)
		}
	}
	if strings.Contains(drawn, "task:t1") || strings.Contains(drawn, "note:n1") {
		t.Errorf("RefIDs off still draws the ids:\n%s", drawn)
	}

	m.RefIDs = true
	drawn = strings.Join(drawLines(m), "\n")
	if !strings.Contains(drawn, "Write the plan  task:t1") || !strings.Contains(drawn, "Meeting notes  note:n1") {
		t.Errorf("RefIDs on: want label then id:\n%s", drawn)
	}

	// Typing into the field shows its text; a bare id reads back as a ref.
	m.FocusField("parent")
	m.HandleCommand(core.Command{ID: CmdEdit})
	if drawn = strings.Join(drawLines(m), "\n"); !strings.Contains(drawn, "parent   task:t1") {
		t.Errorf("editing: want the field's text:\n%s", drawn)
	}
	m.HandleCommand(core.Command{ID: CmdStop})
	m.SetValue("parent", "t2")
	if got := m.TypedValues()["parent"]; got != (core.Ref{Kind: "task", ID: "t2"}) {
		t.Errorf("pasted bare id = %#v, want task:t2", got)
	}

	m.SetValue("parent", "task:t1")
	if got := m.FilterableText(0); !strings.Contains(got, "Write the plan") {
		t.Errorf("filter text %q lacks the label", got)
	}
	if v := m.View("f"); v.Props["valueLabels"] == nil {
		t.Error("view has no valueLabels prop")
	}
}
