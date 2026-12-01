package table

import (
	"testing"

	"ofam.dev/ochazuke/traits"
)

func rowIDs(rows []Row) string {
	s := ""
	for i, r := range rows {
		if i > 0 {
			s += ","
		}
		s += r.ID
	}
	return s
}

// The row filter narrows rows by cells, ANDs with the text query, and reports
// truthful facts; clearing it restores every row.
func TestRowFilterNarrowsAndComposesWithQuery(t *testing.T) {
	m := sample()
	m.SetRowFilter(traits.RowFilter{Key: "kind=go", Label: "kind: go", Match: func(s traits.RowSubject) bool {
		return s.Fields["kind"] == "go"
	}})
	if got := rowIDs(m.Filtered()); got != "1,2,5" {
		t.Fatalf("row filter: got %q", got)
	}
	m.Filter("main", MatchSubstring)
	if got := rowIDs(m.Filtered()); got != "5" {
		t.Fatalf("row filter AND query: got %q", got)
	}
	f := m.ContextFrame("", "t").Facts
	if f["rowFilterActive"] != true || f["rowFilterMatches"] != 3 || f["rowFilterTotal"] != 5 || f["rowCount"] != 1 {
		t.Fatalf("facts: %v", f)
	}
	m.SetRowFilter(traits.RowFilter{})
	if got := m.FilteredCount(); got != 1 {
		t.Fatalf("cleared row filter keeps the query: got %d rows", got)
	}
	if f := m.ContextFrame("", "t").Facts; f["rowFilterActive"] != false {
		t.Fatalf("cleared facts: %v", f)
	}
}
