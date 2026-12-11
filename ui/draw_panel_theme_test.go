package ui

import (
	"strings"
	"testing"
)

// panelCell returns the styled cell at (x, y) of a 40-column frame.
func panelCell(f Frame, x, y int) string {
	return semanticCell(strings.Split(f.ANSI, "\n")[y], x, 40)
}

// TestPanelTonesAreOptIn: a theme without the panel tones passes the token
// check and draws nested panels as before: the focused chain's frames in
// the accent, no interior fill and nothing dimmed.
func TestPanelTonesAreOptIn(t *testing.T) {
	th := DefaultDarkTheme()
	for _, name := range Tokens().Optional {
		if _, ok := th.Tones[name]; ok {
			t.Fatalf("preset defines optional tone %s", name)
		}
		if th.Tone(name) != (ToneStyle{}) {
			t.Errorf("%s draws %+v in a theme without it", name, th.Tone(name))
		}
	}
	f, solved := Render(panelTree(), th, "a", 40, 6)
	left, right, b := solved.Rects["left"], solved.Rects["right"], solved.Rects["b"]
	if cell := panelCell(f, left.X, left.Y); !strings.Contains(cell, sgrFg(th, "accent")) {
		t.Errorf("focused panel frame = %q, want the accent", cell)
	}
	if cell := panelCell(f, left.X+1, left.Y+1); strings.Contains(cell, sgrBg(th, "focus.bg")) {
		t.Errorf("focused panel interior is filled: %q", cell)
	}
	dim := newStyler(th).sgr(ToneStyle{Dim: true})
	for x := right.X + 1; x < right.X+right.W-1; x++ {
		if cell := panelCell(f, x, b.Y); strings.HasPrefix(cell, strings.TrimSuffix(dim, "m")) {
			t.Fatalf("unfocused panel content is dimmed at %d: %q", x, cell)
		}
	}
}

// TestPanelFocusTones: only the innermost panel holding the focus draws the
// panel.focus tones (in the focus colour WithFocusColor chose); the panel
// around it keeps the containment accent; a row with its own background
// keeps it over the interior fill.
func TestPanelFocusTones(t *testing.T) {
	th := panelTheme()
	focus := sgrFg(th, "focus")
	if th.Color("focus") != "#ff00ff" || th.Tone(tonePanelFocusBorder).Fg != "#ff00ff" || th.Tone(tonePanelFocusTitle).Fg != "#ff00ff" {
		t.Fatalf("panel focus tones do not follow WithFocusColor: %+v %+v", th.Tone(tonePanelFocusBorder), th.Tone(tonePanelFocusTitle))
	}
	f, solved := Render(panelTree(), th, "a", 40, 6)
	outer, left, a := solved.Rects["outer"], solved.Rects["left"], solved.Rects["a"]
	for _, pos := range [][2]int{{left.X, left.Y}, {left.X + left.W - 1, left.Y + 1}, {left.X, left.Y + left.H - 1}} {
		if cell := panelCell(f, pos[0], pos[1]); !strings.Contains(cell, focus) {
			t.Errorf("innermost frame cell %v = %q, want the focus colour", pos, cell)
		}
	}
	if cell := panelCell(f, left.X+3, left.Y); !strings.Contains(cell, focus) || !strings.Contains(cell, sgrBg(th, tonePanelFocusTitle)) || !strings.Contains(cell, "L") {
		t.Errorf("innermost title = %q, want panel.focus.title", cell)
	}
	if cell := panelCell(f, left.X+1, a.Y); !strings.Contains(cell, sgrBg(th, tonePanelFocusBg)) {
		t.Errorf("innermost interior = %q, want panel.focus.bg", cell)
	}
	if cell := panelCell(f, a.X, a.Y); strings.Contains(cell, sgrBg(th, tonePanelFocusBg)) {
		t.Errorf("the focused row lost its own background to the fill: %q", cell)
	}
	for _, pos := range [][2]int{{outer.X, outer.Y}, {outer.X + 3, outer.Y}, {outer.X, outer.Y + 1}} {
		cell := panelCell(f, pos[0], pos[1])
		if strings.Contains(cell, focus) || !strings.Contains(cell, sgrFg(th, "accent")) {
			t.Errorf("outer panel cell %v = %q, want the accent, not panel.focus", pos, cell)
		}
	}
	if cell := panelCell(f, outer.X+1, outer.Y+outer.H-2); strings.Contains(cell, sgrBg(th, tonePanelFocusBg)) {
		t.Errorf("outer panel interior is filled: %q", cell)
	}
}

// TestPanelUnfocusedOverlay: a panel without the focus keeps the unfocused
// frame and draws its content under panel.unfocused. The dimmed drawing is
// never cached, so moving the focus between the panels on one Renderer
// draws exactly what a fresh one does (each panel's second row is cached
// undimmed while its panel holds the focus).
func TestPanelUnfocusedOverlay(t *testing.T) {
	th := panelTheme()
	st := newStyler(th)
	dimText := st.sgr(mergeTone(st.tone("text"), th.Tone(tonePanelUnfocused)))
	r := NewRenderer(64)
	for _, step := range []struct{ focus, panel, leaf string }{{"a", "right", "b"}, {"b", "left", "a"}, {"a", "right", "b"}} {
		f, solved := r.Render(panelTree(), th, step.focus, 40, 6)
		fresh, _ := Render(panelTree(), th, step.focus, 40, 6)
		if f.ANSI != fresh.ANSI {
			t.Fatalf("focus %s: a reused renderer drew\n%q\nwant\n%q", step.focus, f.ANSI, fresh.ANSI)
		}
		p, leaf := solved.Rects[step.panel], solved.Rects[step.leaf+"2"]
		if cell := panelCell(f, p.X, p.Y); cell != st.paint("╭", th.Tone("unfocused.border")) {
			t.Errorf("focus %s: unfocused frame = %q, want unfocused.border", step.focus, cell)
		}
		if cell := panelCell(f, leaf.X, leaf.Y); !strings.HasPrefix(cell, dimText) {
			t.Errorf("focus %s: unfocused content = %q, want %q", step.focus, cell, dimText)
		}
	}
}

func panelTheme() Theme {
	th := DefaultDarkTheme().WithFocusColor("#ff00ff")
	th.Tones[tonePanelFocusBorder] = ToneStyle{Fg: "focus", Bold: true}
	th.Tones[tonePanelFocusTitle] = ToneStyle{Fg: "focus", Bg: "surface.focus", Bold: true}
	th.Tones[tonePanelFocusBg] = ToneStyle{Bg: "surface.focus"}
	th.Tones[tonePanelUnfocused] = ToneStyle{Dim: true}
	return th
}

func panelTree() ViewNode {
	leaf := func(id string) ViewNode {
		return ViewNode{ID: id, Kind: KindText, Focusable: true, Props: map[string]any{"text": "text " + id}, CacheKey: 1}
	}
	return ViewNode{ID: "outer", Kind: KindPanel, Title: "Outer", Children: []ViewNode{{Kind: KindHStack, Children: []ViewNode{
		{ID: "left", Kind: KindPanel, Title: "Left", Children: []ViewNode{leaf("a"), leaf("a2")}},
		{ID: "right", Kind: KindPanel, Title: "Right", Children: []ViewNode{leaf("b"), leaf("b2")}},
	}}}}
}
