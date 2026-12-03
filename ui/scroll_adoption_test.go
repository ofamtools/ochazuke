package ui

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"slices"
	"strconv"
	"strings"
	"testing"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/layout"
	"ofam.dev/ochazuke/traits"
)

// pendingKinds lists leaf kinds that scroll but do not yet keep
// Renderer.ScrollOff rows around the focused row. TestScrollFollowKindsPad
// fails when a pending kind passes, so the map can only shrink (same pattern
// as legacyLineCeilings in hygiene_test.go).
var pendingKinds = map[string]string{}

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

// --- trait contract for kinds (kind_traits.json + NodeTargets) -------------

// kindContractPending lists "<kind> <command>" pairs whose default trait the
// kind declares but the generic adapter cannot yet honour on screen, each
// with its reason. TestKindTraitsHonoured fails when a pending pair passes,
// so the map can only shrink.
var kindContractPending = map[string]string{
	"form motion.scroll.down": "ui/draw_form.go ignores an explicit offset prop, so the drawn form does not move with the target (lane U5: form offset)",
	"form motion.scroll.up":   "ui/draw_form.go ignores an explicit offset prop, so the drawn form does not move with the target (lane U5: form offset)",
}

// TestEveryKindDeclaresTraits: every leaf kind (content) has a row in the
// kind table, with its default traits or, when it has none, a note saying
// why; a kind that is not a leaf (layout) has no row unless it has a contract
// fixture proving its traits are honoured (KindScroll). A new kind fails
// here until it says which traits it can honour.
func TestEveryKindDeclaresTraits(t *testing.T) {
	fixtures := kindContractFixtures()
	for _, k := range allKinds(t) {
		spec, ok := KindTraits[k]
		switch {
		case isLeafKind(k) && !ok:
			t.Errorf("leaf kind %q has no row in kind_traits.json: declare the traits it can honour, or none with a note", k)
		case ok && len(spec.Traits) == 0 && spec.Note == "":
			t.Errorf("kind %q declares no traits and no note saying why", k)
		case ok && len(spec.Traits) > 0 && fixtures[k] == nil:
			t.Errorf("kind %q declares %v but has no contract fixture in kindContractFixtures", k, spec.Traits)
		case !isLeafKind(k) && ok && len(spec.Traits) == 0:
			t.Errorf("layout kind %q has an empty row: drop it", k)
		}
	}
}

// kindContractFixtures builds a 60-item node of each kind with default
// traits, cursor (or offset) on item sel.
func kindContractFixtures() map[string]func(sel int) ViewNode {
	out := map[string]func(sel int) ViewNode{}
	for k, fx := range padFixtures() {
		out[k] = fx.node
	}
	out[KindScroll] = func(sel int) ViewNode {
		var kids []ViewNode
		for i := range padRows {
			kids = append(kids, ViewNode{Kind: KindText, Props: map[string]any{"text": rowLabel(i)}})
		}
		return ViewNode{ID: "x", Kind: KindScroll, Props: map[string]any{"offset": sel}, Children: kids}
	}
	return out
}

// kindRun drives one adapted node through Bind, Render and Observe.
type kindRun struct {
	node    ViewNode
	targets *NodeTargets
	reg     *traits.TargetRegistry
	r       *Renderer
	solved  layout.Solved
}

func newKindRun(node ViewNode) *kindRun {
	k := &kindRun{node: node, targets: NewNodeTargets(), reg: traits.NewTargetRegistry(), r: NewRenderer(0)}
	k.frame()
	return k
}

func (k *kindRun) frame() {
	root := k.targets.Bind(k.node, "x", k.reg)
	_, k.solved = k.r.Render(root, DefaultDarkTheme(), "x", 30, 12)
	k.targets.Observe(k.solved)
}

// drawn returns the drawn cursor (-1 for an offset-mode node) and offset.
func (k *kindRun) drawn() (cursor, offset int) {
	if sc, ok := k.solved.Scrolls["x"]; ok {
		return -1, sc.Offset
	}
	set := k.solved.Items["x"]
	if len(set.Items) == 0 {
		return set.Cursor, -1
	}
	return set.Cursor, set.Items[0].Index
}

// honours runs cmd with the cursor (or offset) on item sel, drawn away from
// both window edges (the window first follows sel+5, then the host moves the
// cursor to sel), and returns what failed, or "".
func honours(build func(int) ViewNode, sel int, cmd string) string {
	k := newKindRun(build(sel + 5))
	k.node = build(sel)
	k.frame()
	c0, o0 := k.drawn()
	if _, ok := k.reg.Dispatch(TargetPath(k.node, "x"), core.Command{ID: cmd}); !ok {
		return "not handled"
	}
	k.frame()
	c1, o1 := k.drawn()
	t := k.targets.Get("x")
	switch {
	case c1 >= 0 && c1 != t.State.Cursor:
		return fmt.Sprintf("drawn cursor %d, target cursor %d", c1, t.State.Cursor)
	case t.hold && o1 != t.State.Offset:
		return fmt.Sprintf("drawn offset %d, target offset %d", o1, t.State.Offset)
	case c0 == c1 && o0 == o1:
		return fmt.Sprintf("nothing moved (cursor %d, offset %d)", c1, o1)
	}
	return ""
}

// TestKindTraitsHonoured: for every kind with default traits, every motion
// command of every trait it declares moves the drawn cursor or offset from
// the middle, through the generic adapter and the renderer, and a motion at
// the end is handled with a truthful edge fact.
func TestKindTraitsHonoured(t *testing.T) {
	fixtures := kindContractFixtures()
	for kind, spec := range KindTraits {
		build := fixtures[kind]
		if build == nil || len(spec.Traits) == 0 {
			continue
		}
		for _, cmd := range kindContractCommands(spec.Traits) {
			key := kind + " " + cmd
			msg := honours(build, padRows/2, cmd)
			why, pending := kindContractPending[key]
			switch {
			case pending && msg == "":
				t.Errorf("%s now passes: remove it from kindContractPending (%s)", key, why)
			case pending:
				t.Logf("pending %s: %s (%s)", key, msg, why)
			case msg != "":
				t.Errorf("%s: %s", key, msg)
			}
		}
		k := newKindRun(build(padRows - 1))
		if _, ok := k.reg.Dispatch([]string{"x"}, core.Command{ID: "motion.page.down"}); !ok {
			t.Errorf("%s: motion.page.down at the end not handled", kind)
		} else if k.targets.Get("x").Facts()["atBottom"] != true {
			t.Errorf("%s: at the end, atBottom = %v", kind, k.targets.Get("x").Facts()["atBottom"])
		}
	}
	for key := range kindContractPending {
		kind, _, _ := strings.Cut(key, " ")
		if _, ok := KindTraits[kind]; !ok {
			t.Errorf("pending %q names a kind with no row", key)
		}
	}
}

// kindContractCommands are the motion commands of the traits' default rows
// (the commands traits.ViewportStep moves).
func kindContractCommands(traitNames []string) []string {
	var out []string
	for _, tr := range traitNames {
		for _, cmd := range traits.TraitCommands(tr) {
			if _, _, ok := traits.ViewportStep(traits.ViewportState{}, traits.ViewportConfig{}, core.Command{ID: cmd}); ok && !slices.Contains(out, cmd) {
				out = append(out, cmd)
			}
		}
	}
	return out
}

// TestKindDefaultTraitsOff: with the kind table's defaults off, a node that
// declares no traits gets no trait frames, as before the table existed.
func TestKindDefaultTraitsOff(t *testing.T) {
	defer func(on bool) { KindDefaultTraits = on }(KindDefaultTraits)
	n := ViewNode{ID: "x", Kind: KindTable, Focusable: true}
	KindDefaultTraits = false
	if got := n.ContextFrames(); len(got) != 0 {
		t.Errorf("defaults off: frames = %+v, want none", got)
	}
	if got := n.EffectiveTraits(); got != nil {
		t.Errorf("defaults off: EffectiveTraits = %v, want nil", got)
	}
	KindDefaultTraits = true
	if got := n.EffectiveTraits(); !slices.Equal(got, KindTraits[KindTable].Traits) {
		t.Errorf("defaults on: EffectiveTraits = %v, want %v", got, KindTraits[KindTable].Traits)
	}
	n.Traits = []string{}
	if got := n.EffectiveTraits(); len(got) != 0 {
		t.Errorf("explicit empty Traits: EffectiveTraits = %v, want none", got)
	}
}
