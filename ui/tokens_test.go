package ui

import (
	"math"
	"strings"
	"testing"
)

// TestPresetsDefineTheTokenSet: every built-in theme defines every colour
// and tone of the token set and nothing else, every tone names roles (never
// a colour value), and the token set's own aliases and defaults name tones
// and roles it has.
func TestPresetsDefineTheTokenSet(t *testing.T) {
	for _, th := range ThemePresets() {
		for _, issue := range th.CheckTokens() {
			t.Errorf("%s: %s %s %s", th.Name, issue.Kind, issue.Name, issue.Note)
		}
	}
	tok := Tokens()
	for alias, target := range tok.Aliases {
		if _, ok := tok.Tones[target]; !ok {
			t.Errorf("alias %s names %s, which is not a tone", alias, target)
		}
	}
	for name, ts := range tok.Defaults {
		if _, ok := tok.Tones[name]; !ok {
			t.Errorf("default for %s, which is not a tone", name)
		}
		for _, c := range []string{ts.Fg, ts.Bg} {
			if _, ok := tok.Roles[c]; c != "" && !ok {
				t.Errorf("default for %s names %s, which is not a colour", name, c)
			}
		}
	}
}

// TestPresetFocusRoles checks both the token assignments and the resolved
// palette so aliases cannot accidentally reuse the exclusive color.
func TestPresetFocusRoles(t *testing.T) {
	for _, th := range ThemePresets() {
		t.Run(th.Name, func(t *testing.T) {
			focus := th.Color("focus")
			if focus == "" {
				t.Fatal("focus role has no color")
			}
			for role := range th.Roles {
				if role != "focus" && strings.EqualFold(th.Color(role), focus) {
					t.Errorf("focus color %q is also assigned to %s", focus, role)
				}
			}
			for name, tone := range th.Tones {
				switch name {
				case "focus.border", "focus.title", "focus.indicator", "border.focus":
					if tone.Fg != "focus" || th.Tone(name).Fg != focus {
						t.Errorf("%s must resolve through focus, got %+v", name, tone)
					}
				default:
					resolved := th.Tone(name)
					if strings.EqualFold(resolved.Fg, focus) || strings.EqualFold(resolved.Bg, focus) {
						t.Errorf("tone %s also draws with focus color %q", name, focus)
					}
				}
			}
			idle, active := th.Tone("input").Bg, th.Tone("input.focus").Bg
			if idle != th.Color("surface.input") || active != th.Color("surface.focus") ||
				luminance(idle) >= luminance(active) {
				t.Errorf("input surface %q must be dimmer than focused surface %q", idle, active)
			}
		})
	}
}

func luminance(hex string) float64 {
	if c := colorOf(hex); c != nil {
		r, g, b, _ := c.RGBA()
		linear := func(v uint32) float64 {
			srgb := float64(v) / 65535
			if srgb <= 0.04045 {
				return srgb / 12.92
			}
			return math.Pow((srgb+0.055)/1.055, 2.4)
		}
		return 0.2126*linear(r) + 0.7152*linear(g) + 0.0722*linear(b)
	}
	return -1
}

// TestCheckTokensReportsDepartures: a theme that lacks a colour, adds an
// unknown one, or gives a tone a colour value is reported, not changed.
func TestCheckTokensReportsDepartures(t *testing.T) {
	th := DefaultDarkTheme()
	delete(th.Roles, "magenta")
	th.Roles["teal"] = "#008080"
	th.Tones["mine"] = ToneStyle{Fg: "#ff0000"}
	got := map[string]string{}
	for _, issue := range th.CheckTokens() {
		got[issue.Kind] = issue.Name
	}
	want := map[string]string{"missing-role": "magenta", "unknown-role": "teal", "unknown-tone": "mine", "tone-value": "mine"}
	for kind, name := range want {
		if got[kind] != name {
			t.Errorf("%s = %q, want %q (all: %v)", kind, got[kind], name, got)
		}
	}
	for _, issue := range th.CheckTokens("mine") {
		if issue.Kind == "unknown-tone" {
			t.Errorf("an app tone passed as extra is not unknown: %+v", issue)
		}
	}
}

// TestToneAliasesAndDefaults: an alias draws the tone it names; a tone the
// theme leaves out draws the token set's default.
func TestToneAliasesAndDefaults(t *testing.T) {
	th := DefaultDarkTheme()
	if th.Tone("warn") != th.Tone("warning") || th.Tone("danger") != th.Tone("error") {
		t.Errorf("warn=%+v warning=%+v danger=%+v error=%+v", th.Tone("warn"), th.Tone("warning"), th.Tone("danger"), th.Tone("error"))
	}
	delete(th.Tones, "focus.bg")
	if got := th.Tone("focus.bg").Bg; got != th.Roles["surface.focus"] {
		t.Errorf("focus.bg without a theme tone = %q, want the default's surface.focus", got)
	}
	if th.SGR("selected") == "" || th.SGR("nosuch") != "" {
		t.Errorf("SGR(selected)=%q SGR(nosuch)=%q", th.SGR("selected"), th.SGR("nosuch"))
	}
}
