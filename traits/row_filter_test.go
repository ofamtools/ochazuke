package traits

import "testing"

type rowFilterableStub struct {
	TextValue
	rf RowFilter
}

func (s *rowFilterableStub) SetRowFilter(f RowFilter)   { s.rf = f }
func (s *rowFilterableStub) ActiveRowFilter() RowFilter { return s.rf }

// The registry reaches a registered list's row filter through the trait and
// reports it in Facts; a list without the hook says so.
func TestFilterRegistryRowFilter(t *testing.T) {
	r := NewFilterRegistry()
	r.Register("list", &rowFilterableStub{})
	r.Register("text", NewTextValue("x"))
	if !r.SetRowFilter("list", RowFilter{Key: "k", Match: func(RowSubject) bool { return true }}) {
		t.Fatal("SetRowFilter on a RowFilterable list returned false")
	}
	if r.SetRowFilter("text", RowFilter{}) {
		t.Fatal("SetRowFilter on a list without the hook returned true")
	}
	f := r.Facts("list", "", false, FilterConfig{})
	if f["rowFilterable"] != true || f["rowFilterActive"] != true || f["rowFilterKey"] != "k" {
		t.Fatalf("facts: %v", f)
	}
	if f := r.Facts("text", "", false, FilterConfig{}); f["rowFilterable"] != false {
		t.Fatalf("text facts: %v", f)
	}
}
