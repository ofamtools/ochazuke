package modal_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/ui"
	"ofam.dev/ochazuke/widgets/commandline"
	"ofam.dev/ochazuke/widgets/form"
	"ofam.dev/ochazuke/widgets/markdown"
	"ofam.dev/ochazuke/widgets/modal"
	"ofam.dev/ochazuke/widgets/palette"
	"ofam.dev/ochazuke/widgets/pathpicker"
	"ofam.dev/ochazuke/widgets/picker"
)

// modalKinds builds one modal of every kind the package can open, holding n
// rows of content (items, fields, lines, entries). It is the registry the
// cross-kind tests below run over; TestModalKindsCoverEveryAdapter fails
// when an adapter type is missing from it.
func modalKinds() map[string]func(n int) modal.Modal {
	names := func(n int) []string {
		out := make([]string, n)
		for i := range out {
			out[i] = fmt.Sprintf("item%02d", i)
		}
		return out
	}
	items := func(n int) []picker.Item {
		var out []picker.Item
		for _, name := range names(n) {
			out = append(out, picker.Item{ID: name, Title: name})
		}
		return out
	}
	return map[string]func(n int) modal.Modal{
		"picker": func(n int) modal.Modal {
			return modal.NewPickerModal(picker.New("p", items(n)), modal.PickerOptions{ID: "kind.picker"})
		},
		"nested": func(n int) modal.Modal {
			pm := picker.New("p", items(n))
			pm.Children = func(it picker.Item) (picker.Level, bool) { return picker.Level{Items: items(2)}, true }
			return modal.NewPickerModal(pm, modal.PickerOptions{ID: "kind.nested"})
		},
		"enum": func(n int) modal.Modal {
			return modal.EnumPicker("kind.enum", form.EnumRequest{Field: "f", Choices: names(n), Required: true, ItemIndex: -1}, nil)
		},
		"ref": func(n int) modal.Modal {
			kinds := make([]modal.RefKindChoice, n)
			for i, name := range names(n) {
				kinds[i] = modal.RefKindChoice{Kind: name}
			}
			return modal.NewRefPicker(modal.RefPickerOptions{ID: "kind.ref", Resolver: modal.RefResolverFuncs{
				Kinds: func([]string) []modal.RefKindChoice { return kinds },
				Items: func(string) []picker.Item { return items(2) },
			}})
		},
		"palette": func(n int) modal.Modal {
			var entries []palette.Entry
			for _, name := range names(n) {
				entries = append(entries, palette.Entry{Spec: core.CommandSpec{ID: "cmd." + name}, Item: picker.Item{ID: "cmd." + name, Title: name}})
			}
			return modal.NewPaletteModal(palette.New("pal", entries), modal.PaletteOptions{ID: "kind.palette"})
		},
		"pathpicker": func(n int) modal.Modal {
			var es []pathpicker.DirEntry
			for _, name := range names(n) {
				es = append(es, pathpicker.DirEntry{Name: name, Path: "/w/" + name})
			}
			pp, err := pathpicker.New(memFS{home: "/w", dirs: map[string][]pathpicker.DirEntry{"/w": es}}, "/w", pathpicker.PickFile)
			if err != nil {
				panic(err)
			}
			return modal.NewPathPickerModal(pp, modal.PathPickerOptions{ID: "kind.pathpicker"})
		},
		"form": func(n int) modal.Modal {
			var specs []core.ParamSpec
			for _, name := range names(n) {
				specs = append(specs, core.ParamSpec{Name: name, Type: core.ParamString})
			}
			return modal.NewFormModal(form.New("f", specs, nil), modal.FormOptions{ID: "kind.form"})
		},
		"confirm": func(n int) modal.Modal {
			return modal.NewConfirmModal(modal.ConfirmOptions{ID: "kind.confirm", Message: strings.Join(names(n), "\n")})
		},
		"markdown": func(n int) modal.Modal {
			return modal.NewMarkdownModal(markdown.New("m", strings.Join(names(n), "\n\n")), modal.MarkdownOptions{ID: "kind.markdown"})
		},
		"content": func(n int) modal.Modal {
			var rows []ui.ViewNode
			for _, name := range names(n) {
				rows = append(rows, ui.ViewNode{ID: name, Kind: ui.KindText, Props: map[string]any{"text": name}, Focusable: true})
			}
			return modal.NewContent(modal.ContentSpec{ID: "kind.content", Children: rows})
		},
		"cmdline": func(n int) modal.Modal {
			cl := commandline.New(commandline.PrefixShell)
			cl.Insert(strings.Join(names(n), " "))
			return modal.NewCommandLineModal(cl, modal.CommandLineOptions{ID: "kind.cmdline"})
		},
	}
}

// TestModalKindsCoverEveryAdapter: every type in package modal with a
// Handle(core.Command) Result method (a Modal adapter) is built by some
// entry of modalKinds, so the cross-kind tests reach every modal kind.
func TestModalKindsCoverEveryAdapter(t *testing.T) {
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, ".", func(fi os.FileInfo) bool { return !strings.HasSuffix(fi.Name(), "_test.go") }, 0)
	if err != nil {
		t.Fatal(err)
	}
	var adapters []string
	for _, pkg := range pkgs {
		for _, f := range pkg.Files {
			for _, d := range f.Decls {
				fn, ok := d.(*ast.FuncDecl)
				if !ok || fn.Recv == nil || fn.Name.Name != "Handle" || fn.Type.Results == nil {
					continue
				}
				res, ok := fn.Type.Results.List[0].Type.(*ast.Ident)
				if !ok || res.Name != "Result" {
					continue
				}
				recv := fn.Recv.List[0].Type
				if star, ok := recv.(*ast.StarExpr); ok {
					recv = star.X
				}
				if id, ok := recv.(*ast.Ident); ok && ast.IsExported(id.Name) {
					adapters = append(adapters, id.Name)
				}
			}
		}
	}
	built := map[string]bool{}
	for _, mk := range modalKinds() {
		built[reflect.TypeOf(mk(3)).Elem().Name()] = true
	}
	slices.Sort(adapters)
	for _, name := range adapters {
		if !built[name] {
			t.Errorf("modal adapter %s has no entry in modalKinds", name)
		}
	}
}

// pickerNode is the picker list inside a modal's view: the KindPicker node.
func pickerNode(v ui.ViewNode) *ui.ViewNode {
	var out *ui.ViewNode
	var walk func(n *ui.ViewNode)
	walk = func(n *ui.ViewNode) {
		if out != nil {
			return
		}
		if n.Kind == ui.KindPicker {
			out = n
			return
		}
		for i := range n.Children {
			walk(&n.Children[i])
		}
	}
	walk(&v)
	return out
}

// pickerKinds are the modal kinds whose view holds a picker list.
func pickerKinds(t *testing.T) map[string]func(n int) modal.Modal {
	out := map[string]func(n int) modal.Modal{}
	for name, mk := range modalKinds() {
		if pickerNode(mk(3).View(100, 40)) != nil {
			out[name] = mk
		}
	}
	if len(out) == 0 {
		t.Fatal("no modal kind holds a picker")
	}
	names := slices.Sorted(maps.Keys(out))
	t.Logf("picker kinds: %v", names)
	return out
}

// TestStackPickerStartReachesEveryPicker: the stack decides where every
// picker modal kind (from modalKinds) starts, one case per global value
// (own start, all in the list, all in the filter line), and a per-picker
// rule matching the modal ID wins over the global value.
func TestStackPickerStartReachesEveryPicker(t *testing.T) {
	inFilter := func(m modal.Modal) bool { return m.Mode() == modal.ModePickerFilter }
	for name, mk := range pickerKinds(t) {
		own := inFilter(mk(5))
		for _, c := range []struct {
			global string
			rules  []modal.PickerStartRule
			want   bool
		}{
			{modal.PickerStartOwn, nil, own},
			{modal.PickerStartList, nil, false},
			{modal.PickerStartFilter, nil, true},
			{modal.PickerStartList, []modal.PickerStartRule{{Match: "kind.*", Start: modal.StartFilter}}, true},
			{modal.PickerStartFilter, []modal.PickerStartRule{{Match: "other", Start: modal.StartList}, {Match: "kind.*", Start: modal.StartList}}, false},
		} {
			st := modal.NewStack()
			st.SetPickerStart(c.global, c.rules)
			m := mk(5)
			s := st.Push(core.State{}, m)
			if got := inFilter(m); got != c.want {
				t.Errorf("%s global=%q rules=%v: starts in filter=%v, want %v", name, c.global, c.rules, got, c.want)
			}
			if frame := s.Modals[len(s.Modals)-1]; frame.Mode != m.Mode() {
				t.Errorf("%s global=%q: pushed frame mode %q, modal mode %q", name, c.global, frame.Mode, m.Mode())
			}
		}
	}
}

// overlayRect is m's overlay rect drawn by st on a w x h terminal.
func overlayRect(st *modal.Stack, m modal.Modal, w, h int) (rw, rh int) {
	ov := st.View(m, w, h)
	r := ui.Measure(ov, ui.Theme{}, "", w, h).Rects[ov.ID]
	return r.W, r.H
}

// TestStackSizesEveryModalKind runs over every modal kind (modalKinds) and
// the size table (modal.DefaultSizes): every kind has a row; with the
// fixed-size policy on, a modal holding 2 rows and one holding 40 are drawn
// the same size (only rows marked "content" keep their content height),
// and that size is the row's percent of the terminal, so a bigger terminal
// draws it proportionally bigger. With the policy off, the policy rows
// (form, content) size to their content again.
func TestStackSizesEveryModalKind(t *testing.T) {
	rows := map[string]modal.SizeRule{}
	for _, r := range modal.DefaultSizes() {
		rows[r.Kind] = r
	}
	for _, fixed := range []bool{true, false} {
		st := modal.NewStack()
		st.SetSizes(nil, fixed)
		for name, mk := range modalKinds() {
			kind := mk(2).(modal.Kinded).ModalKind()
			row, ok := rows[kind]
			if !ok {
				t.Errorf("%s: kind %q has no row in sizes.json", name, kind)
				continue
			}
			sw, sh := overlayRect(st, mk(2), 100, 40)
			bw, bh := overlayRect(st, mk(40), 100, 40)
			fixedHeight := row.Sizing == modal.SizingFixed || (row.Sizing == modal.SizingPolicy && fixed)
			if sw != bw || sw != 100*row.WidthPct/100 {
				t.Errorf("fixed=%v %s: width %d (2 rows) / %d (40 rows), want %d", fixed, name, sw, bw, row.WidthPct)
			}
			switch {
			case fixedHeight && (sh != bh || sh != 40*row.HeightPct/100):
				t.Errorf("fixed=%v %s: height %d (2 rows) / %d (40 rows), want %d%% of 40", fixed, name, sh, bh, row.HeightPct)
			case !fixedHeight && row.Sizing == modal.SizingPolicy && sh == bh:
				t.Errorf("fixed=%v %s: content-sized but 2 rows and 40 rows both draw %d high", fixed, name, sh)
			}
			if fixedHeight {
				if w2, h2 := overlayRect(st, mk(2), 200, 80); w2 != 200*row.WidthPct/100 || h2 != 80*row.HeightPct/100 {
					t.Errorf("fixed=%v %s: on 200x80 drawn %dx%d, want %d%% x %d%%", fixed, name, w2, h2, row.WidthPct, row.HeightPct)
				}
			}
		}
	}
}

// TestStackSizeRulesOverride: a host row by modal ID wins over a row by
// kind, both win over the modal's own size, and a "content" row lets a
// modal size to its content even under the fixed-size policy.
func TestStackSizeRulesOverride(t *testing.T) {
	kinds := modalKinds()
	st := modal.NewStack()
	st.SetSizes([]modal.SizeRule{
		{Match: "kind.picker", WidthPct: 50, HeightPct: 40},
		{Kind: modal.KindPicker, WidthPct: 90, HeightPct: 90},
		{Kind: modal.KindForm, Sizing: modal.SizingContent},
	}, true)
	if w, h := overlayRect(st, kinds["picker"](3), 100, 40); w != 50 || h != 16 {
		t.Errorf("ID row: picker drawn %dx%d, want 50x16", w, h)
	}
	if w, h := overlayRect(st, kinds["enum"](3), 100, 40); w != 90 || h != 36 {
		t.Errorf("kind row: enum picker drawn %dx%d, want 90x36", w, h)
	}
	if _, sh := overlayRect(st, kinds["form"](2), 100, 40); sh == 28 {
		t.Errorf("content row: form drawn %d high, want its content height", sh)
	}
}

// closeSpy records whether a modal was closed.
type closeSpy struct {
	modal.Modal
	closed *bool
}

func (c closeSpy) OnClose(r modal.CloseReason) { *c.closed = true; c.Modal.OnClose(r) }

// TestEveryModalKindPromotesToAPage: modal.tab on every modal kind
// (modalKinds) comes back as a Detach result; Detach takes the modal off
// the stack without closing it; Docked draws the very view the overlay
// held (same node IDs) as a page panel with no overlay size; and the
// detached modal keeps handling its commands (a picker's cursor moves).
func TestEveryModalKindPromotesToAPage(t *testing.T) {
	for name, mk := range modalKinds() {
		var closed bool
		m := mk(5)
		st := modal.NewStack()
		s := st.Push(core.State{}, closeSpy{Modal: m, closed: &closed})
		res := st.HandleTop(core.Command{ID: modal.CmdTab})
		if !res.Handled || !res.Detach {
			t.Errorf("%s: modal.tab -> %+v, want Handled and Detach", name, res)
			continue
		}
		s, got := st.Detach(s)
		if got == nil || got.ID() != m.ID() || st.Len() != 0 || len(s.Modals) != 0 || closed {
			t.Errorf("%s: Detach -> %v, stack %d, frames %d, closed %v", name, got, st.Len(), len(s.Modals), closed)
			continue
		}
		ov := m.View(100, 40)
		page := modal.Docked(m.View(100, 40))
		if page.Kind != ui.KindPanel || page.Props["widthPct"] != nil || page.Props["heightPct"] != nil || page.Box.Flex != 1 {
			t.Errorf("%s: docked page = kind %q props %v box %+v", name, page.Kind, page.Props, page.Box)
		}
		if !slices.Equal(nodeIDs(ov.Children), nodeIDs(page.Children)) || page.Scope != ov.Scope || page.Title != ov.Title {
			t.Errorf("%s: docked page does not hold the overlay's view", name)
		}
		if pickerNode(ov) != nil {
			before, _ := selectedRow(t, m)
			m.Handle(core.Command{ID: "motion.down"})
			if after, _ := selectedRow(t, m); after == before {
				t.Errorf("%s: the detached picker no longer moves (row %d)", name, after)
			}
		}
	}
}

func nodeIDs(ns []ui.ViewNode) []string {
	var out []string
	var walk func(ns []ui.ViewNode)
	walk = func(ns []ui.ViewNode) {
		for _, n := range ns {
			out = append(out, n.ID)
			walk(n.Children)
		}
	}
	walk(ns)
	return out
}

func selectedRow(t *testing.T, m modal.Modal) (sel, rows int) {
	t.Helper()
	n := pickerNode(m.View(100, 40))
	items, _ := n.Props["items"].([]any)
	sel, _ = n.Props["selected"].(int)
	return sel, len(items)
}

// TestStackWrapReachesEveryPicker: with the stack's wrap on, every picker
// modal kind (from modalKinds) moves from its first row to its last on
// motion.up right after it opens, and from the last back to the first on
// motion.down; with wrap off both motions stop at the ends.
func TestStackWrapReachesEveryPicker(t *testing.T) {
	for _, wrap := range []bool{true, false} {
		for name, mk := range pickerKinds(t) {
			st := modal.NewStack()
			st.SetWrap(wrap)
			var s core.State
			m := mk(5)
			s = st.Push(s, m)
			first, rows := selectedRow(t, m)
			m.Handle(core.Command{ID: "motion.up"})
			got, _ := selectedRow(t, m)
			want := first
			if wrap {
				want = rows - 1
			}
			if got != want {
				t.Errorf("wrap=%v %s: motion.up from row %d of %d -> %d, want %d", wrap, name, first, rows, got, want)
			}
			m.Handle(core.Command{ID: "motion.bottom"})
			m.Handle(core.Command{ID: "motion.down"})
			got, _ = selectedRow(t, m)
			want = rows - 1
			if wrap {
				want = 0
			}
			if got != want {
				t.Errorf("wrap=%v %s: motion.down from the last row -> %d, want %d", wrap, name, got, want)
			}
			_ = s
		}
	}
}
