package themecheck

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// TestScanFindsPlantedLiterals plants one of each finding in a temporary
// tree and checks the scan reports exactly those, and that theme data's
// roles table and well-named tones are not findings.
func TestScanFindsPlantedLiterals(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("a.go", "package a\n"+
		"var c = \"#ff0000\"\n"+
		"var s = \"\\x1b[31m\"\n"+
		"var r = \"\\x1b[7m\"\n"+
		"var x = ToneStyle{Fg: \"accent\"}\n"+
		"var b = Badge{Tone: \"nosuch\"}\n"+
		"var d = Span{Bg: \"surface.focus\"}\n"+
		"var ok = Badge{Tone: \"warning\"}\n"+
		"// \"#00ff00\" in a comment is not a finding\n")
	write("a_test.go", "package a\nvar c = \"#ff0000\"\n")
	write("theme.json", `{
  // a theme
  "roles": {"accent": "#82aaff", "text": "#ffffff"},
  "tones": {"accent": {"fg": "accent"}, "bad": {"fg": "#000000", "bg": "nosuchrole"}},
  "nodes": [{"tone": "muted"}, {"tone": "danger"}, {"color": "#123456"}, {"props": ["rowToken", "magenta"]}]
}`)
	hits, err := Scan(dir, DefaultTokenSet())
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, h := range hits {
		got = append(got, h.File+":"+h.Category+":"+h.Name)
	}
	want := []string{
		"a.go:hex:", "a.go:sgr:", "a.go:sgr-attr:", "a.go:tonestyle-go:",
		"a.go:tone-undefined:nosuch", "a.go:role-direct:surface.focus",
		"theme.json:tone-hex:#000000", "theme.json:role-undefined:nosuchrole",
		"theme.json:hex:#123456", "theme.json:role-direct:magenta",
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("hits:\n got %q\nwant %q", got, want)
	}
	kept, unused := Filter(hits, []Allow{{Path: "a.go", Category: CatHex, Reason: "test"}, {Path: "gone/", Category: "*", Reason: "stale"}})
	if len(kept) != len(hits)-1 || len(unused) != 1 || unused[0].Path != "gone/" {
		t.Errorf("filter: kept %d of %d, unused %+v", len(kept), len(hits), unused)
	}
}
