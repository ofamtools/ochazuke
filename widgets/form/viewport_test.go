package form

import (
	"fmt"
	"testing"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/traits"
)

// manySpecs returns n text fields named prefix0..prefixN-1 (dotted names when
// prefix ends in ".").
func manySpecs(n int, prefix string) []core.ParamSpec {
	var out []core.ParamSpec
	for i := range n {
		out = append(out, core.ParamSpec{Name: fmt.Sprintf("%s%02d", prefix, i), Type: core.ParamString, Description: fmt.Sprintf("about %d", i)})
	}
	return out
}

func TestHalfAndPageMotionsAndViewportFacts(t *testing.T) {
	m := New("T", manySpecs(60, "f"), nil)
	m.PageSize = 12
	steps := []struct {
		cmd  string
		want int
	}{
		{"motion.half.down", 6}, {"motion.page.down", 18}, {"motion.half.up", 12}, {"motion.page.up", 0}, {"motion.page.up", 0},
	}
	for _, s := range steps {
		if _, ok := m.HandleCommand(core.Command{ID: s.cmd}); !ok || m.ActiveIdx != s.want {
			t.Fatalf("%s: handled %v, active %d, want %d", s.cmd, ok, m.ActiveIdx, s.want)
		}
	}
	if _, ok := m.HandleCommand(core.Command{ID: "motion.scroll.down"}); ok {
		t.Error("motion.scroll.down must stay unhandled: the renderer owns the form offset")
	}

	n := m.View("f")
	if n.Facts["atTop"] != true || n.Facts["atBottom"] != false || n.Facts["empty"] != false || n.Facts["scrollable"] != true {
		t.Errorf("top facts %v", n.Facts)
	}
	if len(n.Traits) != 2 || n.Traits[0] != traits.TraitNav || n.Traits[1] != traits.TraitScroll || n.Filter != nil {
		t.Errorf("an unfiltered flat form declares nav and scroll only: %v %v", n.Traits, n.Filter)
	}
	m.Bottom()
	if n := m.View("f"); n.Facts["atBottom"] != true || n.Facts["atTop"] != false {
		t.Errorf("bottom facts %v", n.Facts)
	}
	if _, ok := m.View("f").Props["scrollOff"]; ok {
		t.Error("ScrollOff 0 must leave the renderer's margin in charge")
	}
	m.SetScrollOff(2)
	if got := m.View("f").Props["scrollOff"]; got != 2 {
		t.Errorf("scrollOff prop %v, want 2", got)
	}
}
