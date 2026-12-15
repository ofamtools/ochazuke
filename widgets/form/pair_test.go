package form

import (
	"testing"

	"ofam.dev/ochazuke/core"
)

func TestRepeatablePairAddAndFlatTabOrder(t *testing.T) {
	specs := []core.ParamSpec{
		{Name: "label", Type: core.ParamString},
		{Name: "custom", Type: core.ParamPair, Repeatable: true, AddLabel: "property"},
	}
	m := New("Properties", specs, map[string]any{"label": "Orders"})
	m.SubmitRow = true
	m.SubmitLabel = "Apply"

	// Initial flat focusable array: [0]=label, [1]=+ Add property, [2]=Apply.
	stops := m.FocusStops()
	if len(stops) != 3 || stops[0].Kind != "field" || stops[1].Kind != "add" || stops[2].Kind != "submit" {
		t.Fatalf("initial stops = %+v", stops)
	}

	// Tab to "+ Add property" button and activate it with Space (CmdToggle).
	m.HandleCommand(core.Command{ID: CmdFocusNext})
	if !m.OnAddRow() || m.FocusIndex() != 1 {
		t.Fatalf("expected OnAddRow at index 1, got idx=%d onAdd=%v", m.FocusIndex(), m.OnAddRow())
	}
	m.HandleCommand(core.Command{ID: CmdToggle})

	// New blank 2-input row appears right above "+ Add property" (before Apply),
	// with focus on its left Key input (Col=0) in editing mode.
	stops = m.FocusStops()
	if len(stops) != 5 {
		t.Fatalf("expected 5 focus stops after 1st add, got %d: %+v", len(stops), stops)
	}
	if stops[1].Kind != "item" || stops[1].Col != 0 || stops[2].Kind != "item" || stops[2].Col != 1 || stops[3].Kind != "add" || stops[4].Kind != "submit" {
		t.Fatalf("unexpected focus stop order: %+v", stops)
	}
	if m.FocusIndex() != 1 || !m.Editing {
		t.Fatalf("expected editing Key at index 1, got idx=%d editing=%v", m.FocusIndex(), m.Editing)
	}

	// Type key "owner", Tab straight to Value (Col=1), type "platform".
	m.HandleCommand(core.Command{ID: CmdInsert, Args: map[string]any{"text": "owner"}})
	m.HandleCommand(core.Command{ID: CmdFocusNext})
	if m.FocusIndex() != 2 || !m.Editing {
		t.Fatalf("Tab from Key should focus Value editing at index 2, got idx=%d editing=%v", m.FocusIndex(), m.Editing)
	}
	m.HandleCommand(core.Command{ID: CmdInsert, Args: map[string]any{"text": "platform"}})

	// Tab to "+ Add property" button (exits editing automatically) and hit Enter (CmdEdit) to add a 2nd row.
	m.HandleCommand(core.Command{ID: CmdFocusNext})
	if m.FocusIndex() != 3 || !m.OnAddRow() || m.Editing {
		t.Fatalf("Tab from Value should land on + Add property not editing, got idx=%d onAdd=%v editing=%v", m.FocusIndex(), m.OnAddRow(), m.Editing)
	}
	m.HandleCommand(core.Command{ID: CmdEdit})
	m.HandleCommand(core.Command{ID: CmdInsert, Args: map[string]any{"text": "tier"}})
	m.HandleCommand(core.Command{ID: CmdFocusNext})
	m.HandleCommand(core.Command{ID: CmdInsert, Args: map[string]any{"text": "core"}})

	// Tab to "+ Add property", Tab to "Apply", hit Enter to submit all pairs at once.
	m.HandleCommand(core.Command{ID: CmdFocusNext})
	m.HandleCommand(core.Command{ID: CmdFocusNext})
	if !m.OnSubmitRow() {
		t.Fatalf("expected OnSubmitRow, got idx=%d stops=%+v", m.FocusIndex(), m.FocusStops())
	}
	res, _ := m.HandleCommand(core.Command{ID: CmdEdit})
	if !res.Submitted {
		t.Fatalf("expected form submitted, errors=%+v", m.Errors)
	}
	pairs, ok := res.Values["custom"].([]core.Pair)
	if !ok || len(pairs) != 2 || pairs[0] != (core.Pair{Key: "owner", Value: "platform"}) || pairs[1] != (core.Pair{Key: "tier", Value: "core"}) {
		t.Fatalf("submitted pairs = %#v (ok=%v)", res.Values["custom"], ok)
	}
}
