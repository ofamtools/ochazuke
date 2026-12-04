package ui

import "testing"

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
