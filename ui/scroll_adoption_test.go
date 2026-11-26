package ui

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"strconv"
	"strings"
	"testing"
)

// pendingKinds lists leaf kinds that scroll but do not yet keep
// Renderer.ScrollOff rows around the focused row. TestScrollFollowKindsPad
// fails when a pending kind passes, so the map can only shrink (same pattern
// as legacyLineCeilings in hygiene_test.go).
var pendingKinds = map[string]string{
	KindForm:   "window is the stateless flush-to-bottom draw_form.go window, not revealScroll",
	KindPicker: "draw_picker.go uses the stateless windowStart, not c.windowStart",
	KindInput:  "multiline input uses the stateless windowStart",
}

func TestEveryLeafKindIsClassified(t *testing.T) {
	for _, k := range []string{KindText, KindMarkdown, KindTable, KindTree, KindInput, KindForm, KindPicker, KindTerminal, KindProgress, KindRaw} {
		if !isLeafKind(k) {
			t.Errorf("fixture list is stale: isLeafKind(%q) is false", k)
		}
	}
	accepted := 0
	for _, k := range allKinds(t) {
		if !isLeafKind(k) {
			continue
		}
		accepted++
		_, fixed := fixedKinds[k]
		_, pending := pendingKinds[k]
		if !scrollFollowKinds[k] && !fixed && !pending {
			t.Errorf("leaf kind %q is in none of scrollFollowKinds, fixedKinds, pendingKinds: decide how it scrolls", k)
		}
	}
}

// allKinds returns every Kind* string constant declared in the ui package
// sources, plus any string case isLeafKind itself accepts, so a kind added to
// either place is checked.
func allKinds(t *testing.T) []string {
	t.Helper()
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, ".", func(fi fs.FileInfo) bool { return !strings.HasSuffix(fi.Name(), "_test.go") }, 0)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	var out []string
	add := func(s string) {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	for _, pkg := range pkgs {
		for _, f := range pkg.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.ValueSpec:
					for i, name := range x.Names {
						if strings.HasPrefix(name.Name, "Kind") && i < len(x.Values) {
							if lit, ok := x.Values[i].(*ast.BasicLit); ok && lit.Kind == token.STRING {
								if s, err := strconv.Unquote(lit.Value); err == nil {
									add(s)
								}
							}
						}
					}
				case *ast.FuncDecl:
					if x.Name.Name != "isLeafKind" {
						return true
					}
					ast.Inspect(x, func(m ast.Node) bool {
						if lit, ok := m.(*ast.BasicLit); ok && lit.Kind == token.STRING {
							if s, err := strconv.Unquote(lit.Value); err == nil {
								add(s)
							}
						}
						return true
					})
				}
				return true
			})
		}
	}
	return out
}

// padFixture is one 60-row list of a kind, with the focused row chosen by sel.
type padFixture struct {
	node func(sel int) ViewNode
	// head is the number of drawn lines above the first item row.
	head int
}

const padRows = 60

func rowLabel(i int) string { return fmt.Sprintf("row%02d", i) }

func padFixtures() map[string]padFixture {
	items := func() []any {
		var out []any
		for i := range padRows {
			out = append(out, rowLabel(i))
		}
		return out
	}
	return map[string]padFixture{
		KindTree: {head: 0, node: func(sel int) ViewNode {
			var nodes []TreeNode
			for i := range padRows {
				nodes = append(nodes, TreeNode{Label: rowLabel(i)})
			}
			return ViewNode{ID: "x", Kind: KindTree, Focusable: true, Props: map[string]any{"nodes": nodes, "selected": sel}}
		}},
		KindTable: {head: 2, node: func(sel int) ViewNode {
			var rows []any
			for i := range padRows {
				rows = append(rows, []any{rowLabel(i)})
			}
			return ViewNode{ID: "x", Kind: KindTable, Focusable: true, Props: map[string]any{
				"columns": []any{"name"}, "rows": rows, "selected": sel}}
		}},
		KindPicker: {head: 1, node: func(sel int) ViewNode {
			return ViewNode{ID: "x", Kind: KindPicker, Focusable: true, Props: map[string]any{"items": items(), "selected": sel}}
		}},
		KindForm: {head: 0, node: func(sel int) ViewNode {
			var fields []any
			values := map[string]any{}
			for i := range padRows {
				fields = append(fields, map[string]any{"name": rowLabel(i), "type": "string"})
				values[rowLabel(i)] = "v"
			}
			return ViewNode{ID: "x", Kind: KindForm, Focusable: true, Props: map[string]any{"fields": fields, "values": values, "active": sel}}
		}},
		KindInput: {head: 0, node: func(sel int) ViewNode {
			var lines []string
			cursor := 0
			for i := range padRows {
				if i == sel {
					cursor = len(strings.Join(lines, "\n"))
					if i > 0 {
						cursor++
					}
				}
				lines = append(lines, rowLabel(i))
			}
			return ViewNode{ID: "x", Kind: KindInput, Focusable: true, Props: map[string]any{
				"multiline": true, "wrap": false, "value": strings.Join(lines, "\n"), "cursor": cursor}}
		}},
	}
}

// padsAt reports whether the focused row sel sits at least pad rows from the
// top and bottom of the h-row view, unless it is that close to the content's
// own start or end. It returns a description of the failure, or "".
func padsAt(r *Renderer, fx padFixture, sel, h, pad int) string {
	f, _ := r.Render(fx.node(sel), DefaultDarkTheme(), "x", 30, h)
	lines := strings.Split(stripANSI(f.ANSI), "\n")
	row := -1
	for i, l := range lines {
		if strings.Contains(l, rowLabel(sel)) {
			row = i - fx.head
			break
		}
	}
	vh := h - fx.head
	if row < 0 || row >= vh {
		return fmt.Sprintf("row %d not drawn", sel)
	}
	if row < pad && sel >= pad {
		return fmt.Sprintf("row %d drawn %d from top, want >= %d", sel, row, pad)
	}
	if gap := vh - 1 - row; gap < pad && padRows-1-sel >= pad {
		return fmt.Sprintf("row %d drawn %d from bottom, want >= %d", sel, gap, pad)
	}
	return ""
}

// walkPads moves focus down 40 rows then up 20 and returns the first failure.
func walkPads(fx padFixture) string {
	const h, pad = 12, 3
	r := NewRenderer(0)
	r.ScrollOff = pad
	for sel := 0; sel <= 40; sel++ {
		if msg := padsAt(r, fx, sel, h, pad); msg != "" {
			return "down: " + msg
		}
	}
	for sel := 39; sel >= 20; sel-- {
		if msg := padsAt(r, fx, sel, h, pad); msg != "" {
			return "up: " + msg
		}
	}
	return ""
}

func TestScrollFollowKindsPad(t *testing.T) {
	fixtures := padFixtures()
	for k := range scrollFollowKinds {
		fx, ok := fixtures[k]
		if !ok {
			t.Errorf("no padding fixture for scrollFollowKinds entry %q", k)
			continue
		}
		if msg := walkPads(fx); msg != "" {
			t.Errorf("%s: %s", k, msg)
		}
	}
	for k, why := range pendingKinds {
		fx, ok := fixtures[k]
		if !ok {
			t.Errorf("no padding fixture for pending kind %q", k)
			continue
		}
		if msg := walkPads(fx); msg == "" {
			t.Errorf("pending kind %q (%s) now pads: remove it from pendingKinds and add it to scrollFollowKinds", k, why)
		} else {
			t.Logf("pending %s: %s", k, msg)
		}
	}
}
