package ui

import (
	"encoding/json"
	"strings"
	"testing"

	"ofam.dev/ochazuke/buffer"
	"ofam.dev/ochazuke/layout"
)

func semanticTheme() Theme {
	th := DefaultDarkTheme()
	th.Tones["budget.over.border"] = ToneStyle{Fg: "error", Bg: "#000000"}
	th.Tones["budget.over.nav"] = ToneStyle{Fg: "#000000", Bg: "error", Bold: true, Dim: true}
	return th
}

func semanticCell(line string, x, w int) string {
	row, cell := buffer.New(w, 1), buffer.New(1, 1)
	row.SetLine(0, line)
	cell.Blit(row, layout.Rect{X: -x, W: w, H: 1})
	return cell.String()
}

func TestSemanticBorderToken(t *testing.T) {
	th := semanticTheme()
	for _, kind := range []string{KindPanel, KindVStack, KindCard, KindScroll, KindText, KindTerminal, KindOverlay} {
		t.Run(kind, func(t *testing.T) {
			n := ViewNode{ID: "box", Kind: kind, Focusable: true, Border: true, Props: map[string]any{"borderToken": "budget.over.border"}}
			for _, focus := range []string{"", "box"} {
				f, solved := Render(n, th, focus, 12, 4)
				r := solved.Rects["box"]
				rows := strings.Split(f.ANSI, "\n")
				for _, pos := range [][2]int{{r.X, r.Y}, {r.X + r.W - 1, r.Y}, {r.X, r.Y + 1}, {r.X + r.W - 1, r.Y + 1}, {r.X, r.Y + r.H - 1}, {r.X + r.W - 1, r.Y + r.H - 1}} {
					cell := semanticCell(rows[pos[1]], pos[0], 12)
					if !strings.Contains(cell, sgrFg(th, "budget.over.border")) || !strings.Contains(cell, sgrBg(th, "budget.over.border")) {
						t.Fatalf("%s focus=%q border cell %v lacks token colors: %q", kind, focus, pos, cell)
					}
				}
				if focus != "" && !strings.Contains(stripANSI(rows[r.Y]), "┏") {
					t.Fatalf("focused border lost heavy glyph: %q", rows[0])
				}
			}
		})
	}
}

func semanticRowNodes(token string) []ViewNode {
	return []ViewNode{
		{ID: "rows", Kind: KindTree, Focusable: true, Props: map[string]any{"selected": 1, "gutter": true, "nodes": []TreeNode{
			{Label: "Label\ncontinued", RowToken: token, Icon: "*", IconTone: "accent", Gutter: "!", GutterTone: "warning", Meta: []TreeMeta{{Text: "meta", Tone: "muted"}}, Badges: []Badge{{Text: "tag", Tone: "badge.accent"}}},
			{Label: "Selected", RowToken: token}, {Label: "Plain"},
		}}},
		{ID: "rows", Kind: KindPicker, Focusable: true, Props: map[string]any{"selected": 1, "filtering": false, "items": []any{
			map[string]any{"label": "Label", "desc": "meta", "badge": "tag", "rowToken": token},
			map[string]any{"label": "Selected", "rowToken": token}, "Plain",
		}}},
		{ID: "rows", Kind: KindTable, Focusable: true, Props: map[string]any{"selected": 1, "columns": []string{"Name"}, "rows": []any{
			TableRowSpec{Cells: []any{"Label"}, RowToken: token, CellIcons: []string{"*"}, CellTones: []string{"accent"}},
			TableRowSpec{Cells: []any{"Selected"}, RowToken: token}, []any{"Plain"},
		}}},
	}
}

func TestSemanticRowToken(t *testing.T) {
	th := semanticTheme()
	for _, node := range semanticRowNodes("budget.over.nav") {
		t.Run(node.Kind, func(t *testing.T) {
			// Exercise the same public JSON contract used by dynamic views.
			data, err := json.Marshal(node)
			if err != nil {
				t.Fatal(err)
			}
			var n ViewNode
			if err := json.Unmarshal(data, &n); err != nil {
				t.Fatal(err)
			}
			for _, focus := range []string{"", "rows"} {
				f, _ := Render(n, th, focus, 32, 8)
				rows := strings.Split(f.ANSI, "\n")
				for _, line := range rows {
					plain := stripANSI(line)
					switch {
					case strings.Contains(plain, "Label"), strings.Contains(plain, "continued"):
						for x := 0; x < 32; x++ {
							cell := semanticCell(line, x, 32)
							if !strings.Contains(cell, sgrFg(th, "budget.over.nav")) || !strings.Contains(cell, sgrBg(th, "budget.over.nav")) {
								t.Fatalf("whole row token missing at x=%d: %q", x, cell)
							}
						}
					case strings.Contains(plain, "Selected"):
						want := "selected.inactive"
						if focus != "" {
							want = "selected"
						}
						if !strings.Contains(line, sgrBg(th, want)) || strings.Contains(line, sgrBg(th, "budget.over.nav")) {
							t.Fatalf("selection lost precedence: %q", line)
						}
					case strings.Contains(plain, "Plain"):
						if strings.Contains(line, sgrBg(th, "budget.over.nav")) {
							t.Fatalf("row token leaked: %q", line)
						}
					}
				}
			}
		})
	}
	// A text node used as a navigation row can opt into the same whole-row style.
	n := ViewNode{Kind: KindText, Props: map[string]any{"text": "Nav", "rowToken": "budget.over.nav"}}
	f, _ := Render(n, th, "", 12, 1)
	if !strings.Contains(semanticCell(f.ANSI, 11, 12), sgrBg(th, "budget.over.nav")) {
		t.Fatalf("text row padding lost token: %q", f.ANSI)
	}
}

func TestUnknownSemanticTokenNoop(t *testing.T) {
	th := semanticTheme()
	baseline := semanticRowNodes("")
	for _, token := range []string{"missing.token", "#ff0000"} {
		for i, n := range semanticRowNodes(token) {
			n.Border = true
			n.Props["borderToken"] = token
			base := baseline[i]
			base.Border = true
			want, _ := Render(base, th, "rows", 32, 8)
			got, _ := Render(n, th, "rows", 32, 8)
			if got.ANSI != want.ANSI {
				t.Fatalf("%s token %q changed render", n.Kind, token)
			}
		}
	}
}

func TestSemanticTokensOptOut(t *testing.T) {
	th := semanticTheme()
	for _, enabled := range []bool{true, false} {
		n := ViewNode{Kind: KindText, Border: true, Props: map[string]any{"text": "Nav", "borderToken": "budget.over.border", "rowToken": "budget.over.nav", "semanticTokens": enabled}}
		f, _ := Render(n, th, "", 12, 3)
		if got := strings.Contains(f.ANSI, sgrBg(th, "budget.over.nav")); got != enabled {
			t.Fatalf("semanticTokens=%v row enabled=%v", enabled, got)
		}
		if got := strings.Contains(f.ANSI, sgrBg(th, "budget.over.border")); got != enabled {
			t.Fatalf("semanticTokens=%v border enabled=%v", enabled, got)
		}
	}
}
