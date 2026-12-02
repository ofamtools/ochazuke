package form

import (
	"testing"

	"ofam.dev/ochazuke/core"
)

// TestBadgeEnumTogglesBetweenOnAndOff covers an enum field drawn as a badge:
// form.toggle moves between its On and Off values (not cycling), and the
// field style reaches the facts and props.
func TestBadgeEnumTogglesBetweenOnAndOff(t *testing.T) {
	m := New("t", []core.ParamSpec{{Name: "archive", Type: core.ParamString, Enum: []string{"active", "archived", "deleted"}}}, map[string]any{"archive": "active"})
	m.FieldStyles = map[string]FieldStyle{"archive": {Display: DisplayBadge, On: "archived", Off: "active"}}
	for _, want := range []string{"archived", "active", "archived"} {
		m.HandleCommand(core.Command{ID: CmdToggle})
		if got := m.Values["archive"]; got != want {
			t.Fatalf("toggle -> %v, want %s", got, want)
		}
	}
	v := m.View("f")
	if v.Facts["fieldStyle"] != DisplayBadge {
		t.Fatalf("fieldStyle fact = %v", v.Facts["fieldStyle"])
	}
	if _, ok := v.Props["fieldStyles"].(map[string]FieldStyle)["archive"]; !ok {
		t.Fatalf("fieldStyles prop = %#v", v.Props["fieldStyles"])
	}
	if b := ToggleBadge("on", true); b.Tone != ToneBadgeOn {
		t.Fatalf("ToggleBadge tone = %q", b.Tone)
	}
	if got := BadgeLabel(FieldStyle{}, true, false, ""); got != "off" {
		t.Fatalf("BadgeLabel = %q", got)
	}
}

// TestPickOnEnumRequestsChoices covers form.pick on an enum field (and on a
// repeatable enum's add row) and SetChoice writing the picked value back.
func TestPickOnEnumRequestsChoices(t *testing.T) {
	m := New("t", []core.ParamSpec{
		{Name: "priority", Type: core.ParamString, Enum: []string{"low", "high"}, Required: true},
		{Name: "tags", Type: core.ParamString, Enum: []string{"a", "b"}, Repeatable: true},
	}, map[string]any{"priority": "low"})
	fr, ok := m.HandleCommand(core.Command{ID: CmdPick})
	if !ok || fr.PickEnum == nil {
		t.Fatalf("pick on enum = %+v", fr)
	}
	req := *fr.PickEnum
	if req.Field != "priority" || req.Current != "low" || !req.Required || len(req.Choices) != 2 || req.ItemIndex != -1 {
		t.Fatalf("request = %+v", req)
	}
	if !m.SetChoice("priority", req.ItemIndex, "high") || m.Values["priority"] != "high" || !m.Dirty {
		t.Fatalf("SetChoice scalar: %v", m.Values["priority"])
	}

	m.Down() // the tags add row
	fr, _ = m.HandleCommand(core.Command{ID: CmdPick})
	if fr.PickEnum == nil || fr.PickEnum.Field != "tags" || !fr.PickEnum.Repeatable {
		t.Fatalf("pick on repeatable add row = %+v", fr.PickEnum)
	}
	m.SetChoice("tags", -1, "b")
	m.SetChoice("tags", 0, "a")
	if got := m.Values["tags"].([]string); len(got) != 1 || got[0] != "a" {
		t.Fatalf("tags = %v", got)
	}
}
