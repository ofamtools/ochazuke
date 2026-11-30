package picker

import (
	"testing"

	"ofam.dev/ochazuke/traits"
)

// The row filter narrows items before the query; both must pass.
func TestRowFilterNarrowsItems(t *testing.T) {
	m := New("t", items())
	m.SetRowFilter(traits.RowFilter{Key: "has-ref-or-delta", Match: func(s traits.RowSubject) bool {
		return s.Ref != nil || s.ID == "4"
	}})
	if got := ids(m.Filtered()); got != "1,4" {
		t.Fatalf("row filter: got %q", got)
	}
	m.SetQuery("delta")
	if got := ids(m.Filtered()); got != "4" {
		t.Fatalf("row filter AND query: got %q", got)
	}
	f := m.View("p").Facts
	if f["rowFilterActive"] != true || f["rowFilterMatches"] != 2 || f["count"] != 1 {
		t.Fatalf("facts: %v", f)
	}
}
