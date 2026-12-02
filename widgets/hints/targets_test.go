package hints

import (
	"reflect"
	"strings"
	"testing"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/ui"
)

// TestTargetsFromViewLabelsNestedContent: one walk labels the layout
// containers and the content inside them, rows and fields included, each at
// the cell where it is drawn, in reading order; the item geometry survives
// the subtree cache.
func TestTargetsFromViewLabelsNestedContent(t *testing.T) {
	rows := []any{[]any{"Split palette"}, []any{"Focus hints"}, []any{"Fix filter"}, []any{"Release"}}
	tree := ui.ViewNode{ID: "root", Kind: ui.KindHStack, Children: []ui.ViewNode{
		{ID: "tasks", Kind: ui.KindPanel, Title: "Tasks", Children: []ui.ViewNode{{
			ID: "tasks.list", Kind: ui.KindTable, Focusable: true, CacheKey: 7,
			Props: map[string]any{"columns": []any{"Task"}, "rows": rows, "selected": 1},
		}}},
		{ID: "edit", Kind: ui.KindPanel, Title: "Edit", Children: []ui.ViewNode{{
			ID: "edit.form", Kind: ui.KindForm, Focusable: true,
			Props: map[string]any{"fields": []core.ParamSpec{{Name: "title"}, {Name: "status"}}, "active": 0},
		}}},
	}}
	r := ui.NewRenderer(8)
	frame, solved := r.Render(tree, ui.Theme{}, "edit.form", 80, 14)
	lines := strings.Split(stripANSI(frame.ANSI), "\n")
	targets := TargetsFromView(tree, solved, "edit.form")

	byID := map[string]Target{}
	labels := map[string]bool{}
	for i, tg := range targets {
		byID[tg.ID] = tg
		if labels[tg.Label] {
			t.Fatalf("label %q given twice: %+v", tg.Label, targets)
		}
		labels[tg.Label] = true
		if i > 0 && (tg.Rect.Y < targets[i-1].Rect.Y || tg.Rect.Y == targets[i-1].Rect.Y && tg.Rect.X < targets[i-1].Rect.X) {
			t.Fatalf("targets not in reading order at %d: %+v", i, targets)
		}
	}
	if c := byID["tasks"]; c.Kind != KindContainer || c.Owner != "tasks.list" {
		t.Fatalf("Tasks panel target = %+v, want a container owning tasks.list", c)
	}
	if c := byID["edit"]; c.Kind != KindContainer || c.Owner != "edit.form" {
		t.Fatalf("Edit panel target = %+v, want a container owning edit.form", c)
	}
	for i, row := range []string{"Split palette", "Focus hints", "Fix filter", "Release"} {
		it, ok := byID["tasks.list#"+string(rune('0'+i))]
		if !ok || it.Kind != KindItem || it.Owner != "tasks.list" || it.Index != i || it.Cursor != 1 || it.Place != "Tasks" || it.Container != "tasks" {
			t.Fatalf("row %d target = %+v (ok=%v)", i, it, ok)
		}
		if line := lines[it.Rect.Y]; !strings.Contains(line, row) {
			t.Fatalf("row %q target on line %d %q", row, it.Rect.Y, line)
		}
	}
	for i, field := range []string{"title", "status"} {
		it, ok := byID["edit.form#"+string(rune('0'+i))]
		if !ok || it.Kind != KindItem || it.Value != field || !strings.Contains(lines[it.Rect.Y], field) {
			t.Fatalf("field %q target = %+v (ok=%v)", field, it, ok)
		}
	}
	want := []core.Command{{ID: core.CmdFocusTo, Args: map[string]any{"id": "tasks.list"}}, {ID: "motion.down", Count: 2}}
	if got := byID["tasks.list#3"].Steps(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Steps = %+v, want %+v", got, want)
	}

	_, cached := r.Render(tree, ui.Theme{}, "edit.form", 80, 14)
	if r.Stats.CacheHits == 0 || !reflect.DeepEqual(cached.Items, solved.Items) {
		t.Fatalf("cached render items = %+v (hits=%d), want %+v", cached.Items, r.Stats.CacheHits, solved.Items)
	}
	if rect, ok := Locate(byID["tasks.list#2"], cached); !ok || rect != byID["tasks.list#2"].Rect {
		t.Fatalf("Locate = %+v %v", rect, ok)
	}
}
