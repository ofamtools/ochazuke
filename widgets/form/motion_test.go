package form

import (
	"fmt"
	"testing"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/traits"
	"ofam.dev/ochazuke/ui"
)

// nestedSpecs is 60 text fields in six groups at two levels under
// GroupPrefixFull: a > a.p, a.q, a.r and b > b.s, b.t, b.u, ten fields each.
func nestedSpecs() []core.ParamSpec {
	var out []core.ParamSpec
	for i, g := range []string{"a.p", "a.q", "a.r", "b.s", "b.t", "b.u"} {
		for j := range 10 {
			out = append(out, core.ParamSpec{Name: fmt.Sprintf("%s.f%02d", g, i*10+j), Type: core.ParamString})
		}
	}
	return out
}

func nestedForm() *Model {
	m := New("T", nestedSpecs(), nil)
	m.GroupBy = GroupPrefixFull
	return m
}

func (m *Model) headerRows() []int {
	var out []int
	for i, r := range m.navRows() {
		if r.Kind == rowGroup {
			out = append(out, i)
		}
	}
	return out
}

// formFrame renders m at 40x12 and returns the first drawn nav row and the
// drawn active row.
func formFrame(t *testing.T, r *ui.Renderer, m *Model) (first, active int) {
	t.Helper()
	_, solved := r.Render(m.View("f"), ui.DefaultDarkTheme(), "f", 40, 12)
	set := solved.Items["f"]
	if len(set.Items) == 0 {
		t.Fatal("the form drew no rows")
	}
	return set.Items[0].Index, set.Cursor
}

// TestScrollMotionsMoveTheDrawnForm: in a 60-field grouped form at height 12
// (11 rows above the pinned submit line) with margin 3, ctrl+e moves the view
// one row while the active field stays, until the field would leave the
// margin, then the field moves with it; ctrl+y reverses it; a count is the
// same as repeating; the next other motion releases the offset without a jump.
func TestScrollMotionsMoveTheDrawnForm(t *testing.T) {
	m := nestedForm()
	m.SetScrollOff(3)
	m.SetViewportHeight(11)
	r := ui.NewRenderer(0)
	r.ScrollOff = 3
	for range 7 {
		m.HandleCommand(core.Command{ID: "motion.down"})
		formFrame(t, r, m)
	}
	field := m.ActiveFieldName()
	if first, active := formFrame(t, r, m); first != 0 || active != 7 {
		t.Fatalf("start: first row %d active %d, want 0 and 7", first, active)
	}
	scroll := func(id string, wantFirst, wantActive int) {
		t.Helper()
		if _, ok := m.HandleCommand(core.Command{ID: id}); !ok {
			t.Fatalf("%s not handled", id)
		}
		first, active := formFrame(t, r, m)
		if first != wantFirst || active != wantActive || m.ActiveIdx != wantActive {
			t.Fatalf("%s: drawn first row %d active %d (model %d), want %d and %d", id, first, active, m.ActiveIdx, wantFirst, wantActive)
		}
	}
	for i := 1; i <= 3; i++ {
		scroll("motion.scroll.down", i, 7)
	}
	if m.ActiveFieldName() != field {
		t.Fatalf("active field %q, want %q unchanged", m.ActiveFieldName(), field)
	}
	scroll("motion.scroll.down", 4, 7)
	for i := 5; i <= 8; i++ {
		scroll("motion.scroll.down", i, i+3) // at the top margin: the field moves with the view
	}
	for i := 7; i >= 1; i-- {
		scroll("motion.scroll.up", i, min(11, i+7)) // the field stays until the bottom margin
	}
	scroll("motion.scroll.up", 0, 7)
	scroll("motion.scroll.up", 0, 7) // at the top: handled, nothing moves
	if got := m.View("f").Props["offset"]; got != 0 {
		t.Errorf("ctrl+y at the top: offset prop %v, want 0", got)
	}

	twin := nestedForm()
	twin.SetScrollOff(3)
	twin.SetViewportHeight(11)
	twin.ActiveIdx = 7
	twin.HandleCommand(core.Command{ID: "motion.scroll.down", Count: 3})
	m.HandleCommand(core.Command{ID: "motion.scroll.down"})
	m.HandleCommand(core.Command{ID: "motion.scroll.down"})
	m.HandleCommand(core.Command{ID: "motion.scroll.down"})
	if twin.Offset != m.Offset || twin.ActiveIdx != m.ActiveIdx || twin.View("f").Props["offset"] != m.View("f").Props["offset"] {
		t.Errorf("3 ctrl+e: offset %d active %d, three ctrl+e: offset %d active %d", twin.Offset, twin.ActiveIdx, m.Offset, m.ActiveIdx)
	}

	held, _ := formFrame(t, r, m)
	m.HandleCommand(core.Command{ID: "motion.down"})
	if m.OffsetHeld || m.View("f").Props["offset"] != nil {
		t.Fatal("motion.down keeps the held offset")
	}
	if first, _ := formFrame(t, r, m); first != held {
		t.Errorf("releasing the offset moved the view: first row %d, want %d", first, held)
	}
}

// TestUnscrolledFormLeavesTheOffsetToTheRenderer: a form that never gets a
// scroll motion emits no "offset" prop, so the renderer's own follow draws
// it exactly as before the form kept an offset.
func TestUnscrolledFormLeavesTheOffsetToTheRenderer(t *testing.T) {
	m := nestedForm()
	for _, id := range []string{"motion.down", "motion.page.down", "motion.half.up", "motion.bottom", "motion.block.prev", "motion.top"} {
		m.HandleCommand(core.Command{ID: id})
		if v, ok := m.View("f").Props["offset"]; ok {
			t.Fatalf("after %s the form emits offset %v", id, v)
		}
	}
}

// TestBlockMotionsWalkGroupHeaders: `}` and `{` walk the group headers of a
// two-level grouped form in drawing order, with counts, report the edges, and
// step over a folded group as one row.
func TestBlockMotionsWalkGroupHeaders(t *testing.T) {
	m := nestedForm()
	headers := m.headerRows()
	if len(headers) != 8 {
		t.Fatalf("headers %v, want 8 (a, a.p, a.q, a.r, b, b.s, b.t, b.u)", headers)
	}
	block := func(id string, count, want int) {
		t.Helper()
		if _, ok := m.HandleCommand(core.Command{ID: id, Count: count}); !ok {
			t.Fatalf("%s not handled", id)
		}
		if m.ActiveIdx != want {
			t.Fatalf("%d %s: active %d, want %d", count, id, m.ActiveIdx, want)
		}
	}
	for _, h := range headers[1:] {
		block("motion.block.next", 0, h)
	}
	block("motion.block.next", 0, headers[7])
	if f := m.View("f").Facts; f["atLastBlock"] != true || f["atFirstBlock"] != false {
		t.Errorf("last group: facts %v", f)
	}
	m.HandleCommand(core.Command{ID: "motion.down"}) // into b.u's fields
	block("motion.object.prev", 0, headers[7])       // { goes to the current group's header first
	block("motion.block.prev", 2, headers[5])
	block("motion.object.next", 2, headers[7])
	block("motion.block.prev", 7, headers[0])
	block("motion.block.prev", 0, headers[0])
	if f := m.View("f").Facts; f["atFirstBlock"] != true {
		t.Errorf("first group: atFirstBlock %v", f["atFirstBlock"])
	}

	m.ActiveIdx = headers[2] // a.q
	m.HandleCommand(core.Command{ID: traits.FoldCmdClose})
	folded := m.headerRows()
	if m.ActiveIdx != folded[2] || len(m.navRows()) != 60+8-10 {
		t.Fatalf("fold a.q: active %d header %d, %d rows", m.ActiveIdx, folded[2], len(m.navRows()))
	}
	block("motion.block.next", 0, folded[3])
	if folded[3] != folded[2]+1 {
		t.Errorf("the folded group is not one row: headers %v", folded)
	}
	block("motion.block.prev", 0, folded[2])
}

// TestBlockMotionsInAFlatForm: a flat form's blocks are its repeatable
// fields; without any, `}` / `{` are handled, move nothing and say so.
func TestBlockMotionsInAFlatForm(t *testing.T) {
	m := New("T", manySpecs(5, "f"), nil)
	m.ActiveIdx = 2
	for _, id := range []string{"motion.block.next", "motion.block.prev"} {
		if _, ok := m.HandleCommand(core.Command{ID: id}); !ok || m.ActiveIdx != 2 {
			t.Fatalf("%s: handled %v, active %d, want 2", id, ok, m.ActiveIdx)
		}
	}
	if f := m.View("f").Facts; f["atFirstBlock"] != true || f["atLastBlock"] != true {
		t.Errorf("no blocks: facts %v", f)
	}

	specs := manySpecs(4, "f")
	specs[2].Repeatable = true
	m = New("T", specs, map[string]any{"f02": []string{"x", "y"}})
	block := func(id string, want int) {
		t.Helper()
		if _, ok := m.HandleCommand(core.Command{ID: id}); !ok || m.ActiveIdx != want {
			t.Fatalf("%s: handled %v, active %d, want %d", id, ok, m.ActiveIdx, want)
		}
	}
	block("motion.block.next", 2) // f02's first item
	block("motion.block.next", 2) // the last block
	m.ActiveIdx = 5               // f03, after f02's items and "+ Add" row
	block("motion.block.prev", 2)
}
