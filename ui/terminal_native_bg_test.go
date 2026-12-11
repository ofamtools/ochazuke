package ui

import (
	"strings"
	"testing"

	"ofam.dev/ochazuke/layout"
)

func terminalNativeTheme() Theme {
	th := panelTheme()
	th.Tones["canvas"] = ToneStyle{Fg: "text", Bg: "surface"}
	return th
}

func terminalNativeNode(th Theme, native any) ViewNode {
	props := map[string]any{"lines": []string{"D" + th.SGR("success") + "F" + reset + th.SGR("selected") + "B" + reset}, "cursor": map[string]any{"x": 1, "y": 0}}
	if native != nil {
		props["nativeBg"] = native
	}
	return ViewNode{ID: "term", Kind: KindTerminal, Focusable: true, Props: props}
}

func TestTerminalNativeBgFocusedPanel(t *testing.T) {
	th := terminalNativeTheme()
	for _, native := range []any{nil, true, false} {
		root := ViewNode{Kind: KindPanel, ID: "outer", Title: "Outer", Children: []ViewNode{{Kind: KindPanel, ID: "panel", Title: "Title", Children: []ViewNode{
			terminalNativeNode(th, native),
			{Kind: KindText, ID: "chrome", Props: map[string]any{"text": "chrome"}},
		}}}}
		frame, solved := Render(root, th, "term", 40, 9)
		r := solved.InnerRects["term"]
		for _, pos := range [][2]int{{r.X, r.Y}, {r.X + 3, r.Y}, {r.X + r.W - 1, r.Y + r.H - 1}} {
			cell := panelCell(frame, pos[0], pos[1])
			if native == false {
				if !strings.Contains(cell, sgrBg(th, tonePanelFocusBg)) {
					t.Errorf("opt-out cell %v lacks panel fill: %q", pos, cell)
				}
			} else if strings.Contains(cell, "\x1b[") {
				t.Errorf("native=%v default cell %v acquired style: %q", native, pos, cell)
			}
		}
		fg := panelCell(frame, r.X+1, r.Y)
		if !strings.Contains(fg, sgrFg(th, "success")) {
			t.Errorf("PTY foreground missing: %q", fg)
		}
		if native != false && (strings.Contains(fg, sgrBg(th, "canvas")) || strings.Contains(fg, sgrBg(th, tonePanelFocusBg))) {
			t.Errorf("PTY foreground inherited theme background: %q", fg)
		}
		if cell := panelCell(frame, r.X+2, r.Y); native != false {
			want := semanticCell(th.SGR("selected")+"B"+reset, 0, 1)
			if cell != want {
				t.Errorf("PTY ANSI style changed: %q, want %q", cell, want)
			}
		} else if !strings.Contains(cell, sgrBg(th, "selected")) {
			t.Errorf("PTY explicit background missing: %q", cell)
		}
		p := solved.Rects["panel"]
		if cell := panelCell(frame, p.X, p.Y); !strings.Contains(cell, sgrFg(th, tonePanelFocusBorder)) {
			t.Errorf("focus border missing: %q", cell)
		}
		if cell := panelCell(frame, p.X+3, p.Y); !strings.Contains(cell, sgrFg(th, tonePanelFocusTitle)) || !strings.Contains(cell, sgrBg(th, tonePanelFocusTitle)) {
			t.Errorf("focus title missing: %q", cell)
		}
		chrome := solved.Rects["chrome"]
		if cell := panelCell(frame, chrome.X, chrome.Y); !strings.Contains(cell, sgrBg(th, tonePanelFocusBg)) {
			t.Errorf("non-terminal chrome lacks panel fill: %q", cell)
		}
		if cell := panelCell(frame, 0, 0); !strings.Contains(cell, sgrBg(th, "canvas")) {
			t.Errorf("outer chrome lacks canvas: %q", cell)
		}
		if frame.Cursor.X != r.X+1 || frame.Cursor.Y != r.Y {
			t.Errorf("terminal cursor moved during composition: %+v, rect %+v", frame.Cursor, r)
		}
	}
}

func TestTerminalNativeBgOverlay(t *testing.T) {
	th := terminalNativeTheme()
	term := terminalNativeNode(th, nil)
	term.Box = layout.Constraints{Flex: 1}
	root := ViewNode{Kind: KindVStack, Children: []ViewNode{term, {Kind: KindOverlay, ID: "dialog", Title: "Dialog", Children: []ViewNode{{Kind: KindText, Props: map[string]any{"text": "opaque"}}}}}}
	frame, solved := Render(root, th, "term", 40, 9)
	o, ok := solved.Rects["dialog"]
	tr := solved.InnerRects["term"]
	if !ok || o.W <= 0 || o.H <= 0 || o.X <= tr.X || o.X+o.W >= tr.X+tr.W || o.Y < tr.Y || o.Y+o.H > tr.Y+tr.H {
		t.Fatalf("overlay must overlap terminal with uncovered left/right cells: overlay=%+v present=%v terminal=%+v", o, ok, tr)
	}
	for y := o.Y; y < o.Y+o.H; y++ {
		for x := o.X; x < o.X+o.W; x++ {
			if cell := panelCell(frame, x, y); !strings.Contains(cell, sgrBg(th, "canvas")) {
				t.Errorf("overlay cell (%d,%d) lacks opaque canvas: %q", x, y, cell)
			}
		}
	}
	for _, x := range []int{o.X - 1, o.X + o.W} {
		if cell := panelCell(frame, x, o.Y+1); cell != " " {
			t.Errorf("uncovered terminal cell %d changed: %q", x, cell)
		}
	}
}

func TestTerminalNativeBgContainerComposition(t *testing.T) {
	th := terminalNativeTheme()
	for _, kind := range []string{KindCard, KindHStack} {
		for _, native := range []any{nil, false} {
			root := ViewNode{Kind: kind, ID: "container", Focusable: true, Children: []ViewNode{terminalNativeNode(th, native)}}
			frame, solved := Render(root, th, "container", 40, 6)
			r := solved.InnerRects["term"]
			cell := panelCell(frame, r.X, r.Y)
			if native == nil && cell != "D" {
				t.Errorf("%s native terminal lost defaults: %q", kind, cell)
			}
			if native == false && !strings.Contains(cell, "48;") {
				t.Errorf("%s opt-out terminal lacks tint: %q", kind, cell)
			}
		}
	}
	frame, _ := Render(terminalNativeNode(th, false), th, "term", 40, 3)
	if cell := panelCell(frame, 0, 0); !strings.Contains(cell, sgrBg(th, "canvas")) {
		t.Errorf("opt-out terminal lacks top-level canvas: %q", cell)
	}
}
