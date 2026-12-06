package modal_test

import (
	"reflect"
	"testing"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/ui"
	"ofam.dev/ochazuke/widgets/modal"
)

func contentRows() []ui.ViewNode {
	row := func(id string) ui.ViewNode {
		return ui.ViewNode{ID: id, Kind: ui.KindText, Scope: "row", Focusable: true,
			Ref: &core.Ref{Kind: "task", ID: id}, Facts: map[string]any{"row": id}}
	}
	return []ui.ViewNode{{ID: "list", Kind: ui.KindVStack, Scope: "list", Children: []ui.ViewNode{row("a"), row("b"), row("c")}}}
}

// behind places ov above a populated page, as an app draws an open modal.
func behind(ov ui.ViewNode) ui.ViewNode {
	return ui.ViewNode{Kind: ui.KindVStack, ID: "page", Scope: "page", Facts: map[string]any{"background": true}, Children: []ui.ViewNode{
		{ID: "index", Kind: ui.KindTable, Scope: "index", Focusable: true},
		ov,
	}}
}

func chainScopes(chain []core.ContextFrame) []string {
	out := make([]string, len(chain))
	for i, f := range chain {
		out[i] = f.Scope
	}
	return out
}

func TestContentModalHostsAnyContent(t *testing.T) {
	children := contentRows()
	m := modal.NewContent(modal.ContentSpec{
		ID: "peek", Title: "Peek", WidthPct: 60, HeightPct: 50,
		Ref: &core.Ref{Kind: "project", ID: "p1"}, Facts: map[string]any{"own": true},
		Children: children, InitialFocus: "b",
	})
	if m.ID() != "peek" || m.Scope() != "peek" || m.Mode() != modal.ModeReader {
		t.Fatalf("identity = %q %q %q", m.ID(), m.Scope(), m.Mode())
	}
	if got := m.FocusID(); got != "modal.peek/b" {
		t.Fatalf("FocusID = %q, want the prefixed InitialFocus", got)
	}

	ov := m.View(80, 24)
	if ov.ID != "modal.peek" || ov.Kind != ui.KindOverlay || ov.Title != "Peek" || ov.Props["widthPct"] != 60 {
		t.Fatalf("overlay = %+v", ov)
	}
	// The overlay carries its own facts (and the modal trap fact) only; each row keeps its own.
	if !reflect.DeepEqual(ov.Facts, map[string]any{"own": true, ui.FactTrapFocus: true}) {
		t.Fatalf("overlay facts = %v, want only the spec's and the trap fact", ov.Facts)
	}
	if row := ov.ByID("modal.peek/c"); row == nil || row.Facts["row"] != "c" {
		t.Fatalf("row c missing or lost its facts: %+v", row)
	}
	// The spec's own nodes are never rewritten.
	if children[0].ID != "list" || children[0].Children[0].ID != "a" {
		t.Fatalf("spec children were changed: %+v", children[0])
	}

	// Behind the modal sits a page: neither its scopes nor its focus leak in.
	root := behind(ov)
	chain := ui.ContextChain(root, m.FocusID(), nil)
	want := []string{"row", "trait.ref", "list", "peek", "trait.ref", "trait.overlay", "app"}
	if got := chainScopes(chain); !reflect.DeepEqual(got, want) {
		t.Fatalf("chain = %v, want %v", got, want)
	}
	if chain[0].Subject == nil || chain[0].Subject.ID != "b" || chain[3].Subject.ID != "p1" {
		t.Fatalf("chain subjects = %+v / %+v", chain[0].Subject, chain[3].Subject)
	}
	for _, f := range ui.Focusables(root, nil) {
		if f.ID == "index" {
			t.Fatalf("background node is focusable behind the modal")
		}
	}
}

func TestContentModalFocusStaysInside(t *testing.T) {
	m := modal.NewContent(modal.ContentSpec{ID: "peek", Children: contentRows()})
	m.View(80, 4)
	steps := []struct {
		cmd  core.Command
		want string
	}{
		{core.Command{ID: "motion.down"}, "b"},
		{core.Command{ID: "motion.down", Count: 5}, "c"},
		{core.Command{ID: "motion.down"}, "c"},
		{core.Command{ID: core.CmdFocusNext}, "a"},
		{core.Command{ID: core.CmdFocusPrev}, "c"},
		{core.Command{ID: "motion.up"}, "b"},
		{core.Command{ID: "motion.top"}, "a"},
		{core.Command{ID: "motion.up"}, "a"},
		{core.Command{ID: "motion.half.down"}, "c"},
		{core.Command{ID: "motion.half.up"}, "a"},
		{core.Command{ID: "motion.bottom"}, "c"},
		{core.Command{ID: "motion.page.up"}, "a"},
		{core.Command{ID: "motion.page.down"}, "c"},
	}
	for i, st := range steps {
		res := m.Handle(st.cmd)
		if !res.Handled || res.Close || res.FocusID != "modal.peek/"+st.want || m.FocusID() != res.FocusID {
			t.Fatalf("step %d %s: result = %+v, focus %q, want %q", i, st.cmd.ID, res, m.FocusID(), st.want)
		}
	}
	if res := m.Handle(core.Command{ID: "record.open"}); res.Handled {
		t.Fatalf("unknown command was handled: %+v", res)
	}
	// The modal owns no drawn offset: ctrl+e/ctrl+y fall through to the
	// content's own targets.
	if m.HandleMotion(core.Command{ID: "motion.scroll.down"}) {
		t.Fatalf("motion.scroll.down was handled by the modal's focus")
	}
	if res := m.Handle(core.Command{ID: modal.CmdCancel}); !res.Handled || !res.Close || res.CloseReason != modal.CloseCancel {
		t.Fatalf("cancel = %+v", res)
	}
}

func TestContentModalRenderHooksAndSettle(t *testing.T) {
	rows := []string{"a", "b"}
	var closed []modal.CloseReason
	var m *modal.ContentModal
	m = modal.NewContent(modal.ContentSpec{
		ID: "dyn", Scope: "dyn.scope", Mode: "fixed",
		ModeFunc:  func() string { return "live" },
		TitleFunc: func(page ui.ViewNode) string { return page.ID + " rows" },
		Render: func(w, h int, focusID string) []ui.ViewNode {
			out := make([]ui.ViewNode, len(rows))
			for i, id := range rows {
				out[i] = ui.ViewNode{ID: id, Kind: ui.KindText, Focusable: true, Facts: map[string]any{"focused": id == focusID}}
			}
			return out
		},
		InitialFocus: "b",
		OnCommand: func(cmd core.Command, focusID string) modal.Result {
			switch cmd.ID {
			case modal.CmdCancel:
				return modal.Result{Handled: true, Status: "kept open on " + focusID, SetStatus: true}
			case "jump":
				return modal.Result{Handled: true, FocusID: "a"}
			}
			return modal.Result{}
		},
		OnClose: func(r modal.CloseReason) { closed = append(closed, r) },
	})
	if m.Scope() != "dyn.scope" || m.Mode() != "live" {
		t.Fatalf("scope/mode = %q %q", m.Scope(), m.Mode())
	}
	ov := m.View(40, 10)
	if ov.Title != "modal.dyn rows" || ov.ByID("modal.dyn/b").Facts["focused"] != true {
		t.Fatalf("view = %+v", ov)
	}

	// OnCommand runs before the container's own actions.
	if res := m.Handle(core.Command{ID: modal.CmdCancel}); res.Close || res.Status != "kept open on b" {
		t.Fatalf("OnCommand did not win over cancel: %+v", res)
	}
	if res := m.Handle(core.Command{ID: "jump"}); res.FocusID != "modal.dyn/a" || m.FocusID() != "modal.dyn/a" {
		t.Fatalf("OnCommand focus = %+v, FocusID %q", res, m.FocusID())
	}
	// Unhandled commands fall through to the container.
	if res := m.Handle(core.Command{ID: "motion.down"}); res.FocusID != "modal.dyn/b" {
		t.Fatalf("fall-through motion = %+v", res)
	}

	// A move from a focus that is on no node enters at the end it starts from.
	rows = []string{"x", "y", "z"}
	if res := m.Handle(core.Command{ID: core.CmdFocusPrev}); res.FocusID != "modal.dyn/z" {
		t.Fatalf("focus.prev from a stale focus = %+v, want the last node", res)
	}

	// The focused node goes away: the focus settles on InitialFocus, then on
	// the first node, then on the overlay itself.
	rows = []string{"x", "y"}
	if !m.SettleFocus() || m.FocusID() != "modal.dyn/x" {
		t.Fatalf("settle on first: %q", m.FocusID())
	}
	if m.SettleFocus() {
		t.Fatalf("SettleFocus reported a change with a valid focus")
	}
	rows = nil
	if ov := m.View(40, 10); m.FocusID() != ov.ID {
		t.Fatalf("empty content FocusID = %q, want the overlay %q", m.FocusID(), ov.ID)
	}
	if got := chainScopes(ui.ContextChain(behind(m.View(40, 10)), m.FocusID(), nil)); !reflect.DeepEqual(got, []string{"dyn.scope", "trait.overlay", "app"}) {
		t.Fatalf("empty content chain = %v", got)
	}
	if res := m.Handle(core.Command{ID: "motion.down"}); !res.Handled || res.FocusID != "modal.dyn" {
		t.Fatalf("motion with nothing focusable = %+v", res)
	}

	st := modal.NewStack()
	s := st.Push(core.State{}, m)
	if f := s.Modals[0]; f.ID != "dyn" || f.FocusID != "modal.dyn" || f.Mode != "live" {
		t.Fatalf("stack frame = %+v", f)
	}
	st.Pop(s, modal.CloseSubmit)
	if !reflect.DeepEqual(closed, []modal.CloseReason{modal.CloseSubmit}) {
		t.Fatalf("OnClose calls = %v", closed)
	}
}

// TestContentModalPlacement: a content modal's Placement and AnchorID
// reach its overlay as props, and a host size row's placement overrides
// them, so any modal can be placed by data.
func TestContentModalPlacement(t *testing.T) {
	m := modal.NewContent(modal.ContentSpec{ID: "insp", Placement: "opposite", AnchorID: "work.table", Children: contentRows()})
	ov := m.View(80, 24)
	if ov.Props["placement"] != "opposite" || ov.Props["anchorId"] != "work.table" {
		t.Fatalf("overlay props = %v, want placement and anchorId", ov.Props)
	}
	plain := modal.NewContent(modal.ContentSpec{ID: "plain", Children: contentRows()}).View(80, 24)
	if _, ok := plain.Props["placement"]; ok {
		t.Errorf("a modal with no placement got one: %v", plain.Props)
	}
	st := modal.NewStack()
	st.SetSizes([]modal.SizeRule{{Match: "insp", Placement: "left"}}, false)
	if got := st.View(m, 80, 24).Props["placement"]; got != "left" {
		t.Errorf("size row placement = %v, want left", got)
	}
}
