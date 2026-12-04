package themecheck

import (
	"slices"
	"testing"

	"ofam.dev/ochazuke/ui"
)

// TestFrameColours reads 24-bit, 256 and basic colours, and ignores
// defaults and attributes.
func TestFrameColours(t *testing.T) {
	frame := "\x1b[1;38;2;130;170;255mA\x1b[0m\x1b[48;5;12mB\x1b[31;39;49mC\x1b[7mD"
	got := FrameColours(frame)
	want := []string{"#82aaff", "12", "sgr:31"}
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("FrameColours = %q, want %q", got, want)
	}
	if f := ForeignColours(frame, ui.DefaultDarkTheme()); !slices.Equal(f, []string{"12", "sgr:31"}) {
		t.Errorf("ForeignColours = %q", f)
	}
}

// TestRenderedFrameUsesOnlyThemeColours: a frame the renderer draws holds
// only the colours of the theme it drew with, under every preset.
func TestRenderedFrameUsesOnlyThemeColours(t *testing.T) {
	root := ui.ViewNode{ID: "root", Kind: ui.KindPanel, Title: "Panel", Children: []ui.ViewNode{
		{ID: "title", Kind: ui.KindText, Tone: "title", Props: map[string]any{"text": "Title"}},
		{ID: "body", Kind: ui.KindText, Tone: "muted", Badges: []ui.Badge{{Text: "ok", Tone: "success"}, {Text: "hint", Tone: "hint.label"}},
			Props: map[string]any{"text": "body", "spans": []ui.ToneSpan{{From: 0, To: 2, Tone: "error", Bg: "focus.bg"}}}},
	}}
	for _, th := range ui.ThemePresets() {
		frame, _ := ui.Render(root, th, "body", 40, 6)
		if len(FrameColours(frame.ANSI)) == 0 {
			t.Fatalf("%s: frame has no colours: %q", th.Name, frame.ANSI)
		}
		if f := ForeignColours(frame.ANSI, th); len(f) > 0 {
			t.Errorf("%s: colours outside the theme: %q", th.Name, f)
		}
	}
}
