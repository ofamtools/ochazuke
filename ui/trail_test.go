package ui

import (
	"strings"
	"testing"
)

func crumbs(labels ...string) []Crumb {
	out := make([]Crumb, len(labels))
	for i, l := range labels {
		out[i] = Crumb{Label: l, Command: "up", Count: len(labels) - 1 - i}
	}
	out[len(out)-1].Command = ""
	return out
}

func trailRows(opts TrailOptions, root ViewNode, focus string, w, h int) []string {
	r := NewRenderer(4)
	r.Trail = opts
	f, _ := r.Render(root, DefaultDarkTheme(), focus, w, h)
	rows := strings.Split(stripANSI(f.ANSI), "\n")
	for i := range rows {
		rows[i] = strings.TrimRight(rows[i], " ")
	}
	return rows
}

// One renderer for every placement: header draws a line above the region,
// title writes the trail into the region's frame, off draws neither.
func TestTrailPlacements(t *testing.T) {
	region := txt("body")
	region.ID, region.Focusable = "r", true
	region.SetTrail(crumbs("Root", "Docs", "Plans"))
	region.Box.Flex = 1
	page := ViewNode{ID: "p", Kind: KindPanel, Title: "Page", Children: []ViewNode{region}}

	rows := trailRows(TrailOptions{}, page, "r", 40, 5)
	wantInner(t, rows[1:3], "Root › Docs › Plans", "body")
	if !strings.Contains(rows[0], "Page") {
		t.Fatalf("header placement kept the frame title: %q", rows[0])
	}

	rows = trailRows(TrailOptions{Placement: TrailTitle, Separator: "/"}, page, "r", 40, 5)
	if !strings.Contains(rows[0], "Root / Docs / Plans") || strings.Contains(rows[0], "Page") {
		t.Fatalf("title placement: %q", rows[0])
	}
	wantInner(t, rows[1:2], "body")

	rows = trailRows(TrailOptions{Placement: TrailOff}, page, "r", 40, 5)
	wantInner(t, rows[1:2], "body")
	if !strings.Contains(rows[0], "Page") {
		t.Fatalf("off kept the frame title: %q", rows[0])
	}
}

// Narrow trails collapse from the middle, keeping the root and the current
// level for as long as they fit.
func TestTrailTruncatesInTheMiddle(t *testing.T) {
	cs := crumbs("Root", "Alpha", "Beta", "Gamma", "Current")
	for _, tc := range []struct {
		w    int
		want string
	}{
		{80, "Root › Alpha › Beta › Gamma › Current"},
		{30, "Root › … › Gamma › Current"},
		{20, "Root › … › Current"},
		{12, "… › Current"},
		{8, "… › Cur…"},
	} {
		got, spans := trailLine(cs, DefaultTrailSeparator, tc.w)
		if got != tc.want {
			t.Errorf("w=%d: %q, want %q", tc.w, got, tc.want)
		}
		if last := spans[len(spans)-1]; last.Tone != "crumb.current" {
			t.Errorf("w=%d: last span tone %q", tc.w, last.Tone)
		}
	}
}

// Nested regions compose: the innermost trail on the focus path draws once,
// with the outer crumbs first; TrailAt and TrailCommand read the same trail.
func TestTrailComposesAlongTheFocusPath(t *testing.T) {
	inner := txt("record")
	inner.ID, inner.Focusable = "detail", true
	inner.SetTrail([]Crumb{{Label: "Fix bug"}})
	inner.Box.Flex = 1
	table := txt("table")
	table.ID, table.Focusable = "table", true
	table.Box.Flex = 1
	page := ViewNode{ID: "page", Kind: KindVStack, Children: []ViewNode{table, inner}}
	page.SetTrail([]Crumb{
		{Label: "Nouns", Command: "route.open", Args: map[string]any{"route": "explorer"}},
		{Label: "Tasks", Command: "focus.to", Args: map[string]any{"id": "table"}},
	})

	rows := trailRows(TrailOptions{}, page, "table", 40, 6)
	wantRows(t, rows[:2], "Nouns › Tasks", "table")
	rows = trailRows(TrailOptions{}, page, "detail", 40, 6)
	if strings.Count(strings.Join(rows, "\n"), "Nouns") != 1 {
		t.Fatalf("one trail per trail root:\n%s", strings.Join(rows, "\n"))
	}
	if !strings.Contains(strings.Join(rows, "\n"), "Nouns › Tasks › Fix bug") {
		t.Fatalf("composed trail missing:\n%s", strings.Join(rows, "\n"))
	}

	trail := TrailAt(page, "detail")
	if got := TrailPath(trail, ""); got != "Nouns › Tasks › Fix bug" {
		t.Fatalf("TrailAt = %q", got)
	}
	cmd, ok := TrailCommand(trail, 1)
	if !ok || cmd.ID != "focus.to" || cmd.Args["id"] != "table" {
		t.Fatalf("TrailCommand(1) = %+v %v", cmd, ok)
	}
	if cmd, ok = TrailCommand(trail, -3); !ok || cmd.ID != "route.open" {
		t.Fatalf("TrailCommand(-3) = %+v %v", cmd, ok)
	}
	if _, ok = TrailCommand(trail, 2); ok {
		t.Fatal("the current level names no command")
	}

	// An overlay starts its own scope: its trail never inherits the page's.
	pick := ViewNode{ID: "pick", Kind: KindText, Focusable: true}
	pick.SetTrail(crumbs("A", "B"))
	modal := ViewNode{ID: "m", Kind: KindOverlay, Children: []ViewNode{pick}}
	page.Children = append(page.Children, modal)
	if got := TrailPath(TrailAt(page, "pick"), ""); got != "A › B" {
		t.Fatalf("overlay trail = %q", got)
	}
	facts := page.Children[2].Children[0].traitFacts()
	if facts[FactTrailDepth] != 1 || facts[FactTrailPath] != "A › B" {
		t.Fatalf("trail facts = %v", facts)
	}
}

// A measured region keeps its content height plus the trail line.
func TestTrailLineAddsARowToMeasuredRegions(t *testing.T) {
	region := ViewNode{ID: "r", Kind: KindText, Props: map[string]any{"text": "one\ntwo"}}
	region.SetTrail(crumbs("A", "B"))
	page := ViewNode{Kind: KindVStack, Children: []ViewNode{region, txt("after")}}
	rows := trailRows(TrailOptions{}, page, "", 20, 6)
	wantRows(t, rows[:4], "A › B", "one", "two", "after")
}

// wantInner compares rows drawn inside a frame, without its side borders.
func wantInner(t *testing.T, rows []string, want ...string) {
	t.Helper()
	got := make([]string, len(rows))
	for i, r := range rows {
		got[i] = strings.TrimSpace(strings.Trim(r, "│┃"))
	}
	wantRows(t, got, want...)
}
