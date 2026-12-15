package ui

import (
	"strings"
	"testing"

	"ofam.dev/ochazuke/buffer"
	"ofam.dev/ochazuke/core"
)

func TestDrawFormPairTwoInputsAndAddButton(t *testing.T) {
	node := ViewNode{
		ID:        "f",
		Kind:      KindForm,
		Focusable: true,
		Props: map[string]any{
			"fields": []core.ParamSpec{
				{Name: "label", Type: core.ParamString},
				{Name: "custom", Type: core.ParamPair, Repeatable: true, AddLabel: "property"},
			},
			"values": map[string]any{
				"label":  "Orders",
				"custom": []core.Pair{{Key: "owner", Value: "platform"}},
			},
			"active":      2, // focus on right Value input (Col=1) of pair[0]
			"editing":     true,
			"cursor":      8,
			"submitRow":   true,
			"submitLabel": "Apply",
		},
	}

	_, frame, _ := drawTheme(node, DefaultDarkTheme(), "f", 64, 14)
	for _, want := range []string{"label", "Orders", "owner", "platform", "[+ Add property]", "apply"} {
		if !strings.Contains(frame.ANSI, want) {
			t.Errorf("rendered form missing %q:\n%s", want, frame.ANSI)
		}
	}
	if frame.Cursor.Shape != buffer.CursorBar {
		t.Fatalf("expected bar cursor on focused Value input, got %+v", frame.Cursor)
	}
}
