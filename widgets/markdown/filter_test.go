package markdown

import (
	"strings"
	"testing"

	"ofam.dev/ochazuke/traits"
)

// "/" narrows the reader to matching lines under their headings and the
// view declares the filter trait; clearing restores the document.
func TestReaderFilterNarrowsToMatchingLines(t *testing.T) {
	src := "# Alpha\n\nzebra line\n\nother line\n\n# Beta\n\nplain\n"
	m := New("doc", src)
	if !m.Filter("zebra", traits.MatchSubstring) {
		t.Fatal("zebra matched nothing")
	}
	if m.Source != "# Alpha\nzebra line" || m.Document() != src || len(m.Headings) != 1 {
		t.Fatalf("narrowed source %q (document kept %v, %d headings)", m.Source, m.Document() == src, len(m.Headings))
	}
	v := m.View("r")
	if v.Facts["hasFilter"] != true || !strings.Contains(strings.Join(v.Traits, ","), traits.TraitFilter) {
		t.Fatalf("view facts %v traits %v", v.Facts, v.Traits)
	}
	m.Filter("", "")
	if m.Source != src || m.IsFiltered() {
		t.Fatalf("clearing left %q", m.Source)
	}
}
