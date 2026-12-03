package traits

import (
	"slices"
	"testing"
)

func TestViewportFactsScrollOffIsTheEffectiveMargin(t *testing.T) {
	for _, tc := range []struct{ height, scrollOff, want int }{
		{12, 3, 3},
		{5, 3, 2}, // clamped to (5-1)/2
		{0, 3, 0},
	} {
		f := ViewportFacts(ViewportState{Total: 60, Height: tc.height}, ViewportConfig{ScrollOff: tc.scrollOff})
		if got := f["scrollOff"]; got != tc.want {
			t.Errorf("height %d scrollOff %d: fact scrollOff = %v, want %d", tc.height, tc.scrollOff, got, tc.want)
		}
	}
}

func TestScrollRevealXSideScrollOff(t *testing.T) {
	cfg := ScrollConfig{SideScrollOff: 3}
	st := ScrollState{ContentW: 61, ViewW: 20}
	// Moving right: the cursor stays 3 columns from the right edge.
	for x := 0; x <= 60; x++ {
		st = ScrollRevealX(st, cfg, ItemSpan{X: x})
		if right := st.OffsetX + st.ViewW - 1 - x; right < 3 && x < 58 {
			t.Fatalf("right x=%d: %d columns right of the cursor, want >= 3", x, right)
		}
	}
	// Moving left: 3 columns stay on the left until the content start.
	for x := 60; x >= 0; x-- {
		st = ScrollRevealX(st, cfg, ItemSpan{X: x})
		if left := x - st.OffsetX; left < 3 && x >= 3 {
			t.Fatalf("left x=%d: %d columns left of the cursor, want >= 3", x, left)
		}
	}
	if st.OffsetX != 0 {
		t.Errorf("back at column 0: OffsetX = %d, want 0", st.OffsetX)
	}
	// Zero margin keeps the cursor flush, like ScrollReveal.
	if got := ScrollRevealX(ScrollState{ContentW: 61, ViewW: 20}, ScrollConfig{}, ItemSpan{X: 30}).OffsetX; got != 11 {
		t.Errorf("SideScrollOff 0: OffsetX = %d, want 11", got)
	}
}

func TestFilterRegistryEachWalksInIDOrder(t *testing.T) {
	r := NewFilterRegistry()
	r.Register("b", &stubFieldFilterable{})
	r.Register("a", &stubFieldFilterable{})
	var ids []string
	r.Each(func(id string, f Filterable) {
		if f == nil {
			t.Errorf("%s: nil Filterable", id)
		}
		ids = append(ids, id)
	})
	if !slices.Equal(ids, []string{"a", "b"}) {
		t.Errorf("Each visited %v, want [a b]", ids)
	}
	var nilReg *FilterRegistry
	nilReg.Each(func(string, Filterable) { t.Error("nil registry called fn") })
}
