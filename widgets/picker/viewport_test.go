package picker

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/ui"
)

var sgr = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`)

// drawnRow returns the list row (0 = first row under the query) holding
// title, or -1.
func drawnRow(r *ui.Renderer, m *Model, title string, h int) int {
	f, _ := r.Render(m.View("p"), ui.DefaultDarkTheme(), "p", 40, h)
	for i, l := range strings.Split(sgr.ReplaceAllString(f.ANSI, ""), "\n") {
		if strings.Contains(l, title+" ") || strings.HasSuffix(strings.TrimRight(l, " "), title) {
			return i - queryRows
		}
	}
	return -1
}

// A picker told its height and margin keeps the cursor that many rows from
// both edges going down and up, and scroll motions move the drawn window
// exactly as the picker's own offset says (the renderer pads by a different
// value, which the picker's props override).
func TestSetScrollOffAndViewportHeightPadTheDrawnPicker(t *testing.T) {
	const h, pad = 12, 3
	var items []Item
	for i := range 60 {
		items = append(items, Item{ID: fmt.Sprint(i), Title: fmt.Sprintf("row%02d", i)})
	}
	m := New("p", items)
	var _ interface {
		SetScrollOff(int)
		SetViewportHeight(int)
	} = m
	m.SetViewportHeight(h)
	m.SetScrollOff(pad)
	r := ui.NewRenderer(0)
	r.ScrollOff = 1
	vh := h - queryRows
	check := func(dir string) {
		t.Helper()
		sel := m.SelectedIdx
		row := drawnRow(r, m, fmt.Sprintf("row%02d", sel), h)
		if row != sel-m.Offset {
			t.Fatalf("%s sel %d: drawn at row %d, picker offset says %d", dir, sel, row, sel-m.Offset)
		}
		if row < pad && sel >= pad {
			t.Fatalf("%s sel %d: %d rows from the top, want >= %d", dir, sel, row, pad)
		}
		if gap := vh - 1 - row; gap < pad && 59-sel >= pad {
			t.Fatalf("%s sel %d: %d rows from the bottom, want >= %d", dir, sel, gap, pad)
		}
	}
	for range 40 {
		m.HandleCommand(core.Command{ID: "motion.down"})
		check("down")
	}
	for range 20 {
		m.HandleCommand(core.Command{ID: "motion.up"})
		check("up")
	}
	for _, id := range []string{"motion.scroll.down", "motion.scroll.down", "motion.scroll.up", "motion.scroll.up", "motion.scroll.up"} {
		m.HandleCommand(core.Command{ID: id})
		check(id)
	}
}
