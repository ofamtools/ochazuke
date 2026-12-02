package ui

import (
	"strings"
	"testing"
)

// TestFormChoiceStyles covers the bool badge, the enum badge and the
// value-only enum, each against the default (checkbox, radio) display, and
// that every built-in theme defines the badge tokens.
func TestFormChoiceStyles(t *testing.T) {
	form := func(boolStyle, enumStyle string, styles map[string]any) ViewNode {
		return ViewNode{Kind: KindForm, ID: "f", Focusable: true, Props: map[string]any{
			"fields": []any{
				map[string]any{"name": "done", "type": "bool"},
				map[string]any{"name": "archive", "type": "string", "enum": []any{"active", "archived"}},
				map[string]any{"name": "prio", "type": "string", "enum": []any{"low", "mid", "high"}},
			},
			"values":      map[string]any{"done": true, "archive": "active", "prio": "mid"},
			"boolStyle":   boolStyle,
			"enumStyle":   enumStyle,
			"fieldStyles": styles,
		}}
	}
	plain, _, _ := draw(form("", "", nil), "f", 60, 12)
	out := strings.Join(plain, "\n")
	for _, want := range []string{"[x]", "(•) active", "( ) high"} {
		if !strings.Contains(out, want) {
			t.Fatalf("default form misses %q:\n%s", want, out)
		}
	}
	styled, _, _ := draw(form("badge", "value", map[string]any{"archive": map[string]any{"display": "badge", "on": "archived"}}), "f", 60, 12)
	out = strings.Join(styled, "\n")
	for _, want := range []string{"● on", "○ active", " mid ▾"} {
		if !strings.Contains(out, want) {
			t.Fatalf("styled form misses %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "[x]") || strings.Contains(out, "( ) high") {
		t.Fatalf("styled form still draws the defaults:\n%s", out)
	}
	for _, p := range ThemePresets() {
		for _, tok := range []string{"badge.on", "badge.off", "badge.ref"} {
			if _, ok := p.Tones[tok]; !ok {
				t.Errorf("%s: missing %s", p.Name, tok)
			}
		}
	}
}
