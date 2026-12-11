package ui

import (
	"strings"
	"testing"

	"ofam.dev/ochazuke/buffer"
	"ofam.dev/ochazuke/layout"
)

const focusRowW = 24

func focusRow(id string, selected bool, kids ...ViewNode) ViewNode {
	return ViewNode{Kind: KindHStack, ID: id, Focusable: true, Facts: map[string]any{"selected": selected}, Children: kids}
}

func focusRowLabel() ViewNode {
	return ViewNode{Kind: KindText, Tone: "muted", Box: layout.Constraints{FixedW: 6}, Props: map[string]any{"text": "Name"}}
}

func focusRowPage(selected bool, focusGutter any) ViewNode {
	row := focusRow("a", selected, focusRowLabel(), ViewNode{Kind: KindText, Tone: "success", Props: map[string]any{"text": "value"}})
	if focusGutter != nil {
		row.Props = map[string]any{"focusGutter": focusGutter}
	}
	other := focusRow("b", false, focusRowLabel(), ViewNode{Kind: KindText, Props: map[string]any{"text": "other"}})
	return ViewNode{Kind: KindVStack, Children: []ViewNode{row, other}}
}

func focusRowLine(t *testing.T, root ViewNode, th Theme, focus string) (string, Frame) {
	t.Helper()
	frame, _ := Render(root, th, focus, focusRowW, 2)
	return strings.Split(frame.ANSI, "\n")[0], frame
}

func cellHas(line string, x int, sgr string) bool {
	return strings.Contains(semanticCell(line, x, focusRowW), sgr)
}

func TestFocusableStackRowStates(t *testing.T) {
	th := DefaultDarkTheme().WithFocusColor("cyan")
	const labelX, valueX, padX = 2, 8, focusRowW - 1

	focused, _ := focusRowLine(t, focusRowPage(true, nil), th, "a")
	parked, _ := focusRowLine(t, focusRowPage(true, nil), th, "")
	idle, _ := focusRowLine(t, focusRowPage(false, nil), th, "")

	for name, tc := range map[string]struct{ line, want string }{
		"focused": {focused, "▎ Name  value"},
		"parked":  {parked, "▸ Name  value"},
		"idle":    {idle, "  Name  value"},
	} {
		if got := strings.TrimRight(stripANSI(tc.line), " "); got != tc.want {
			t.Errorf("%s row = %q, want %q (the text must not move)", name, got, tc.want)
		}
	}

	if !cellHas(focused, 0, sgrFg(th, "focus.indicator")) {
		t.Errorf("focused row lacks the focus bar: %q", semanticCell(focused, 0, focusRowW))
	}
	for _, x := range []int{0, labelX, valueX, padX} {
		if !cellHas(focused, x, sgrBg(th, "selected")) {
			t.Errorf("focused row cell %d lacks the selected background: %q", x, semanticCell(focused, x, focusRowW))
		}
	}
	if !cellHas(focused, labelX, sgrFg(th, "selected")) || cellHas(focused, labelX, sgrFg(th, "muted")) {
		t.Errorf("focused label must take the selected text colour: %q", semanticCell(focused, labelX, focusRowW))
	}
	if !cellHas(focused, valueX, sgrFg(th, "success")) {
		t.Errorf("focused value lost its own tone: %q", semanticCell(focused, valueX, focusRowW))
	}
	other, _ := focusRowLine(t, focusRowPage(true, nil), DefaultDarkTheme().WithFocusColor("magenta"), "a")
	if semanticCell(other, 0, focusRowW) == semanticCell(focused, 0, focusRowW) {
		t.Error("the focus bar ignores WithFocusColor")
	}

	if !cellHas(parked, 0, sgrFg(th, "muted")) || strings.Contains(parked, sgrFg(th, "focus.indicator")) {
		t.Errorf("parked row must mark the cursor in muted, never in the focus colour: %q", parked)
	}
	for _, x := range []int{0, labelX, valueX, padX} {
		if !cellHas(parked, x, sgrBg(th, "selected.inactive")) {
			t.Errorf("parked row cell %d lacks the selected.inactive background: %q", x, semanticCell(parked, x, focusRowW))
		}
	}
	if !cellHas(parked, labelX, sgrFg(th, "muted")) {
		t.Errorf("parked label must stay muted: %q", semanticCell(parked, labelX, focusRowW))
	}

	for _, sgr := range []string{sgrBg(th, "selected"), sgrBg(th, "selected.inactive"), sgrFg(th, "focus.indicator")} {
		if strings.Contains(idle, sgr) {
			t.Errorf("idle row carries focus or cursor styling %q: %q", sgr, idle)
		}
	}

	off, _ := focusRowLine(t, focusRowPage(true, false), th, "a")
	if got := strings.TrimRight(stripANSI(off), " "); got != "Name  value" {
		t.Errorf("focusGutter:false row = %q, want no gutter", got)
	}
}

func TestFocusableStackRowWithFocusedChild(t *testing.T) {
	th := DefaultDarkTheme()
	input := ViewNode{Kind: KindInput, ID: "in", Focusable: true, Props: map[string]any{"value": "abc", "cursor": 1}}
	root := ViewNode{Kind: KindVStack, Children: []ViewNode{focusRow("a", true, focusRowLabel(), input)}}
	line, frame := focusRowLine(t, root, th, "in")
	if got := strings.TrimRight(stripANSI(line), " "); got != "  Name  ▎abc" {
		t.Errorf("row = %q, want only the input's own focus bar", got)
	}
	if cellHas(line, 0, sgrFg(th, "focus.indicator")) || cellHas(line, 0, sgrBg(th, "selected")) {
		t.Errorf("the row gutter must stay clear while a child holds the focus: %q", semanticCell(line, 0, focusRowW))
	}
	if !cellHas(line, 2, sgrFg(th, "focus.fg")) || cellHas(line, 2, sgrFg(th, "muted")) {
		t.Errorf("label of the edited row must take focus.fg: %q", semanticCell(line, 2, focusRowW))
	}
	if !cellHas(line, 8, sgrFg(th, "focus.indicator")) || !cellHas(line, 9, sgrBg(th, "input.focus")) {
		t.Errorf("the input lost its focus bar or background: %q", line)
	}
	if want := (buffer.Cursor{X: 10, Y: 0, Shape: buffer.CursorBar}); frame.Cursor != want {
		t.Errorf("cursor = %+v, want %+v", frame.Cursor, want)
	}
}

func TestFocusableTextBadgeStates(t *testing.T) {
	const textX, badgeX = 0, 5
	node := func(selected bool) ViewNode {
		return ViewNode{Kind: KindText, ID: "t", Focusable: true, Facts: map[string]any{"selected": selected}, Props: map[string]any{
			"runs": []any{"Flag ", map[string]any{"kind": "badge", "label": "on", "tone": "badge.on"}},
		}}
	}
	th := DefaultDarkTheme().WithFocusColor("cyan")
	focused, _ := focusRowLine(t, node(true), th, "t")
	parked, _ := focusRowLine(t, node(true), th, "")
	idle, _ := focusRowLine(t, node(false), th, "")
	for name, line := range map[string]string{"focused": focused, "parked": parked, "idle": idle} {
		if got := strings.TrimRight(stripANSI(line), " "); got != "Flag on" {
			t.Errorf("%s text = %q", name, got)
		}
	}
	badge := map[string]string{}
	for name, line := range map[string]string{"focused": focused, "parked": parked, "idle": idle} {
		badge[name] = semanticCell(line, badgeX, focusRowW)
	}
	if badge["focused"] == badge["idle"] || badge["parked"] == badge["idle"] || badge["focused"] == badge["parked"] {
		t.Errorf("badge states must all differ: %q", badge)
	}
	if !strings.Contains(badge["focused"], sgrFg(th, "focus.indicator")) {
		t.Errorf("focused badge lacks the focus colour: %q", badge["focused"])
	}
	other, _ := focusRowLine(t, node(true), DefaultDarkTheme().WithFocusColor("magenta"), "t")
	if semanticCell(other, badgeX, focusRowW) == badge["focused"] {
		t.Error("the focused badge ignores WithFocusColor")
	}
	if !cellHas(focused, textX, sgrBg(th, "selected")) || !cellHas(focused, focusRowW-1, sgrBg(th, "selected")) {
		t.Errorf("focused text lacks the selected background: %q", focused)
	}
	if !cellHas(parked, textX, sgrBg(th, "selected.inactive")) || !cellHas(parked, focusRowW-1, sgrBg(th, "selected.inactive")) {
		t.Errorf("parked text lacks the selected.inactive background: %q", parked)
	}
	if strings.Contains(parked, sgrFg(th, "focus.indicator")) {
		t.Errorf("parked text must not use the focus colour: %q", parked)
	}
	if strings.Contains(idle, sgrBg(th, "selected.inactive")) || strings.Contains(idle, sgrBg(th, "selected")) {
		t.Errorf("idle text carries cursor styling: %q", idle)
	}
}
