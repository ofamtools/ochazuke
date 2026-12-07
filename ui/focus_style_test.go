package ui

import (
	"slices"
	"strings"
	"testing"

	"ofam.dev/ochazuke/buffer"
	"ofam.dev/ochazuke/layout"
)

func TestFocusColorPresets(t *testing.T) {
	catalog := FocusColorPresets()
	wantNames := []string{"theme", "amber", "cyan", "magenta", "green", "coral", "violet"}
	var names []string
	for _, preset := range catalog {
		names = append(names, preset.Name)
		if preset.Label == "" || preset.Description == "" {
			t.Errorf("preset %q is missing its label or description", preset.Name)
		}
		if preset.Name == "theme" {
			if preset.DarkHex != "" || preset.LightHex != "" {
				t.Errorf("theme option must inherit the active palette: %+v", preset)
			}
			continue
		}
		if colorOf(preset.DarkHex) == nil || colorOf(preset.LightHex) == nil {
			t.Errorf("preset %q has invalid dark or light preview color", preset.Name)
		}
		for _, th := range ThemePresets() {
			preview := th.WithFocusColor(preset.Name)
			want := preset.LightHex
			if th.Dark {
				want = preset.DarkHex
			}
			if got := preview.Color("focus"); got != want {
				t.Errorf("%s %s = %q, want %q", th.Name, preset.Name, got, want)
			}
			for role := range th.Roles {
				if role != "focus" && strings.EqualFold(want, th.Color(role)) {
					t.Errorf("%s preset %s shares its preview color with %s", th.Name, preset.Name, role)
				}
			}
		}
	}
	if !slices.Equal(names, wantNames) {
		t.Fatalf("catalog names = %v, want %v", names, wantNames)
	}
	catalog[0].Name = "changed"
	if got := FocusColorPresets()[0].Name; got != wantNames[0] {
		t.Errorf("editing returned catalog changed embedded option to %q", got)
	}
}

func TestWithFocusColorClonesTheme(t *testing.T) {
	for _, tc := range []struct {
		base Theme
		cyan string
	}{
		{DefaultDarkTheme(), "#22d3ee"},
		{DefaultLightTheme(), "#0891b2"},
	} {
		t.Run(tc.base.Name, func(t *testing.T) {
			base := tc.base
			original := base.Color("focus")
			for _, option := range []struct{ input, want string }{
				{"cyan", tc.cyan},
				{"#ff00aa", "#ff00aa"},
				{"theme", original},
				{"", original},
				{"#nothex", original},
				{"unknown", original},
			} {
				preview := base.WithFocusColor(option.input)
				if preview.Color("focus") != option.want || base.Color("focus") != original {
					t.Fatalf("WithFocusColor(%q) = %q, want %q (base focus = %q)",
						option.input, preview.Color("focus"), option.want, base.Color("focus"))
				}
				preview.Roles["focus"] = "#000000"
				delete(preview.Tones, "title")
				if base.Color("focus") != original || base.Tones["title"] == (ToneStyle{}) {
					t.Fatal("preview maps share storage with the source theme")
				}
			}
		})
	}
	if got := (Theme{}).WithFocusColor("#ff00aa").Color("focus"); got != "#ff00aa" {
		t.Errorf("explicit color on a zero theme = %q", got)
	}
}

func TestInputFocusGutterPreservesTextAndCursorColumns(t *testing.T) {
	for _, tc := range []struct {
		name    string
		title   string
		props   map[string]any
		w, h    int
		rows    []string
		cursorX int
		cursorY int
	}{
		{"single", "", map[string]any{"value": "abc", "cursor": 1}, 12, 1, []string{"abc"}, 2, 0},
		{"labeled", "Name", map[string]any{"value": "abc", "cursor": 1}, 12, 1, []string{"Name abc"}, 7, 0},
		{"single placeholder", "", map[string]any{"placeholder": "hint"}, 12, 1, []string{"hint"}, 1, 0},
		{"wrapped", "", map[string]any{"multiline": true, "value": "alpha beta", "cursor": 7}, 8, 3, []string{"alpha", "beta", ""}, 2, 1},
		{"unwrapped", "", map[string]any{"multiline": true, "wrap": false, "value": "alpha\nbeta", "cursor": 7}, 8, 3, []string{"alpha", "beta", ""}, 2, 1},
		{"wrapped placeholder", "", map[string]any{"multiline": true, "placeholder": "alpha beta"}, 8, 3, []string{"alpha", "beta", ""}, 1, 0},
		{"unwrapped placeholder", "", map[string]any{"multiline": true, "wrap": false, "placeholder": "hint"}, 8, 3, []string{"hint", "", ""}, 1, 0},
		{"wide text", "", map[string]any{"value": "界a", "cursor": 1}, 8, 1, []string{"界a"}, 3, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			th := DefaultDarkTheme().WithFocusColor("cyan")
			node := ViewNode{Kind: KindInput, ID: "in", Title: tc.title, Focusable: true, Props: tc.props}
			for _, active := range []bool{false, true} {
				target, gutter, tone := "", " ", "input"
				wantCursor := buffer.Cursor{Shape: buffer.CursorHidden}
				if active {
					target, gutter, tone = "in", "▎", "input.focus"
					wantCursor = buffer.Cursor{X: tc.cursorX, Y: tc.cursorY, Shape: buffer.CursorBar}
				}
				frame, _ := Render(node, th, target, tc.w, tc.h)
				if frame.Cursor != wantCursor {
					t.Errorf("focus=%t cursor = %+v, want %+v", active, frame.Cursor, wantCursor)
				}
				rows := strings.Split(frame.ANSI, "\n")
				for y, want := range tc.rows {
					line := rows[y]
					if got := strings.TrimRight(stripANSI(line), " "); strings.TrimRight(gutter+want, " ") != got {
						t.Errorf("focus=%t row %d = %q, want %q", active, y, got, gutter+want)
					}
					mark := semanticCell(line, 0, tc.w)
					if strings.Contains(mark, sgrFg(th, "focus.indicator")) != active {
						t.Errorf("focus=%t row %d indicator = %q", active, y, mark)
					}
					bodyX := 1
					if tc.title != "" {
						bodyX += strW(tc.title) + 1
					}
					if strings.HasPrefix(want, "界") {
						bodyX += 2
					}
					if cell := semanticCell(line, bodyX, tc.w); !strings.Contains(cell, sgrBg(th, tone)) {
						t.Errorf("focus=%t row %d body lacks %s background: %q", active, y, tone, cell)
					}
				}
			}
		})
	}
}

func TestNarrowInputGutterLeavesNoBodyCursor(t *testing.T) {
	for _, props := range []map[string]any{
		{"value": "x"},
		{"value": "x", "multiline": true},
		{"value": "x", "multiline": true, "wrap": false},
	} {
		in := ViewNode{Kind: KindInput, ID: "in", Focusable: true, Props: props}
		f, _ := Render(in, DefaultDarkTheme(), "in", 1, 1)
		if stripANSI(f.ANSI) != "▎" || f.Cursor.Shape != buffer.CursorHidden {
			t.Errorf("one-column input should display only its gutter: frame=%q cursor=%+v", f.ANSI, f.Cursor)
		}
	}
}

func TestOnlyFocusedCardUsesExclusiveColor(t *testing.T) {
	for _, style := range []string{CardBorderRounded, CardBorderNone} {
		t.Run(style, func(t *testing.T) {
			th := DefaultDarkTheme().WithFocusColor("cyan")
			th.CardBorderStyle = style
			root := ViewNode{Kind: KindPanel, ID: "outer", Title: "Container", Children: []ViewNode{
				{Kind: KindVStack, ID: "stack", CacheKey: 9, Children: []ViewNode{
					{Kind: KindCard, ID: "one", Focusable: true, Title: "First", Tone: "warning"},
					{Kind: KindCard, ID: "two", Focusable: true, Title: "Second"},
					{Kind: KindCard, ID: "bare", Focusable: true},
				}},
			}}
			r := NewRenderer(0)
			for _, target := range []string{"one", "two", "bare", ""} {
				f, solved := r.Render(root, th, target, 30, 15)
				active := solved.Rects[target]
				assertFocusCellsWithin(t, f, th, active, 30)
				if target != "bare" && target != "" {
					for _, line := range strings.Split(f.ANSI, "\n")[active.Y : active.Y+active.H] {
						plain := stripANSI(line)
						for _, title := range []string{"First", "Second"} {
							if x := strings.Index(plain, title); x >= 0 &&
								!strings.Contains(semanticCell(line, strW(plain[:x]), 30), sgrFg(th, "focus.title")) {
								t.Errorf("card %s title lacks focus.title: %q", target, line)
							}
						}
					}
					line := strings.Split(f.ANSI, "\n")[active.Y+1]
					if cell := semanticCell(line, active.X+1, 30); !strings.Contains(cell, sgrBg(th, "focus.bg")) {
						t.Errorf("card %s lacks focus.bg: %q", target, cell)
					}
				}
				if style == CardBorderNone && target != "" {
					for _, line := range strings.Split(f.ANSI, "\n")[active.Y : active.Y+active.H] {
						if cell := semanticCell(line, active.X, 30); stripANSI(cell) != "▎" {
							t.Errorf("card %s lacks the rail: %q", target, cell)
						}
					}
				}
			}
		})
	}
}

func TestNestedCardAndInputKeepFocusColorOnTarget(t *testing.T) {
	th := DefaultDarkTheme().WithFocusColor("cyan")
	root := ViewNode{Kind: KindCard, ID: "card", Title: "Card", Focusable: true, Children: []ViewNode{
		{Kind: KindInput, ID: "input", Border: true, Focusable: true, Props: map[string]any{"value": "x"}},
	}}
	f, solved := Render(root, th, "input", 24, 10)
	assertFocusCellsWithin(t, f, th, solved.Rects["input"], 24)
}

func TestFocusedCardWithSemanticBorderUsesInsetMark(t *testing.T) {
	th := semanticTheme()
	card := ViewNode{Kind: KindCard, ID: "card", Focusable: true, Props: map[string]any{"borderToken": "budget.over.border"}}
	f, _ := Render(card, th, "card", 12, 4)
	row := strings.Split(f.ANSI, "\n")[1]
	if got := semanticCell(row, 0, 12); !strings.Contains(got, sgrFg(th, "budget.over.border")) {
		t.Errorf("authored border lost its semantic color: %q", got)
	}
	if got := semanticCell(row, 1, 12); stripANSI(got) != "▎" || !strings.Contains(got, sgrFg(th, "focus.border")) {
		t.Errorf("card inset lacks its exclusive focus mark: %q", got)
	}
}

func TestCachedPreviewRepaintsFocusColor(t *testing.T) {
	r := NewRenderer(0)
	base := DefaultDarkTheme()
	card := ViewNode{Kind: KindCard, ID: "card", Title: "Preview", CacheKey: 1, Focusable: true}
	original, _ := r.Render(card, base, "card", 24, 5)
	last := original
	for _, choice := range []string{"cyan", "violet", "#ff00aa", "theme"} {
		th := base.WithFocusColor(choice)
		frame, solved := r.Render(card, th, "card", 24, 5)
		if frame.ANSI == last.ANSI {
			t.Errorf("preview did not repaint for %q", choice)
		}
		if old := sgrFg(base, "focus.indicator"); choice != "theme" && strings.Contains(frame.ANSI, old) {
			t.Errorf("preview for %q retained the previous theme color", choice)
		}
		assertFocusCellsWithin(t, frame, th, solved.Rects["card"], 24)
		last = frame
	}
	if last != original {
		t.Error("theme preview should repaint the original colors")
	}
}

func assertFocusCellsWithin(t *testing.T, f Frame, th Theme, active layout.Rect, w int) {
	t.Helper()
	fg := sgrFg(th, "focus.indicator")
	bg := strings.Replace(fg, "38;", "48;", 1)
	colored := false
	for y, line := range strings.Split(f.ANSI, "\n") {
		for x := range w {
			cell := semanticCell(line, x, w)
			if strings.Contains(cell, fg) || strings.Contains(cell, bg) {
				colored = true
				if x < active.X || x >= active.X+active.W || y < active.Y || y >= active.Y+active.H {
					t.Fatalf("exclusive color leaked outside %+v at (%d, %d): %q", active, x, y, cell)
				}
			}
		}
	}
	if active.W > 0 && !colored {
		t.Fatalf("active element %+v uses no focus color", active)
	}
}
