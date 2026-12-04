package ochazuke_deps_test

import (
	"os"
	"testing"

	"ofam.dev/ochazuke/ui/themecheck"
)

// TestNoColourLiterals fails on a colour the library draws without the
// theme: a hex or ANSI colour, a raw SGR escape or a Lip Gloss colour outside
// the roles table of theme data, or a tone name the token set (ui/tokens.json)
// does not define. theme_colours_allow.json lists the justified exceptions,
// each with its reason; an entry that allows nothing fails too.
func TestNoColourLiterals(t *testing.T) {
	hits, err := themecheck.Scan(".", themecheck.DefaultTokenSet())
	if err != nil {
		t.Fatal(err)
	}
	doc, err := os.ReadFile("theme_colours_allow.json")
	if err != nil {
		t.Fatal(err)
	}
	allow, err := themecheck.LoadAllow(doc)
	if err != nil {
		t.Fatalf("theme_colours_allow.json: %v", err)
	}
	kept, unused := themecheck.Filter(hits, allow)
	for _, h := range kept {
		t.Errorf("%s:%d: %s %s: %s", h.File, h.Line, h.Category, h.Name, h.Text)
	}
	for _, a := range unused {
		t.Errorf("theme_colours_allow.json: %s (%s) allows nothing; drop it", a.Path, a.Category)
	}
}
