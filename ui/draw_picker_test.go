package ui

import (
	"strings"
	"testing"
)

// A picker whose host asks for a multiline query line draws each line of
// the query on its own row (the picker grows), with the cursor on the row
// it is on; a single-line picker shows a pasted line break as ↵.
func TestPickerMultilineQueryLine(t *testing.T) {
	node := func(multiline bool) ViewNode {
		return ViewNode{ID: "p", Kind: KindPicker, Focusable: true, Props: map[string]any{
			"query": "kind:task\nstatus:open", "cursor": 21, "filtering": true, "multiline": multiline,
			"items": []any{map[string]any{"label": "Fix login"}},
		}}
	}
	r := NewRenderer(0)
	f, _ := r.Render(node(true), DefaultDarkTheme(), "p", 40, 8)
	lines := strings.Split(stripANSI(f.ANSI), "\n")
	if !strings.Contains(lines[0], "❯ kind:task") || !strings.Contains(lines[1], "status:open") || !strings.Contains(lines[2], "Fix login") {
		t.Fatalf("multiline query rows:\n%s", strings.Join(lines, "\n"))
	}
	if f.Cursor.Y != 1 || f.Cursor.X != 3+len("status:open") {
		t.Fatalf("cursor %+v, want row 1 after status:open", f.Cursor)
	}
	if got := measure(ptr(node(true)), 40, ""); got != 3 {
		t.Fatalf("multiline picker measures %d rows, want 3 (two query rows, one item)", got)
	}

	f, _ = r.Render(node(false), DefaultDarkTheme(), "p", 40, 8)
	lines = strings.Split(stripANSI(f.ANSI), "\n")
	if !strings.Contains(lines[0], "kind:task↵status:open") || !strings.Contains(lines[1], "Fix login") {
		t.Fatalf("single-line query row:\n%s", strings.Join(lines, "\n"))
	}
}

func ptr(n ViewNode) *ViewNode { return &n }
