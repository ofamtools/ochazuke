package ochazuke_deps_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"ofam.dev/ochazuke/core"
	otea "ofam.dev/ochazuke/tea"
	"ofam.dev/ochazuke/ui"
	"ofam.dev/ochazuke/widgets/modal"
)

// trapHost is the smallest app over a modal.Stack: a page with one
// focusable node and a stack of content modals drawn with the lower levels
// visible around the top one, run through the Shell's whole input path.
type trapHost struct {
	stack *modal.Stack
	sh    *otea.Shell
}

const cmdSteal = "test.steal" // a page handler that writes the active frame's focus

func newTrapHost(t *testing.T, depth int) *trapHost {
	t.Helper()
	h := &trapHost{stack: modal.NewStack()}
	modes := []core.Mode{{Name: "normal"}}
	for i := 1; i <= depth; i++ {
		modes = append(modes, core.Mode{Name: fmt.Sprintf("m%d", i)})
	}
	km, err := core.NewKeymap(modes, []core.Binding{
		{Keys: []string{"j"}, Command: "motion.down"},
		{Keys: []string{"esc"}, Command: modal.CmdCancel},
	})
	if err != nil {
		t.Fatal(err)
	}
	e := core.NewEngine(km)
	toTop := func(s core.State, c core.Command) core.StepResult {
		return core.Next(h.stack.ApplyResult(s, h.stack.HandleTop(c)))
	}
	e.Handle("motion.down", toTop)
	e.Handle(modal.CmdCancel, toTop)
	e.Handle(cmdSteal, func(s core.State, c core.Command) core.StepResult {
		f := s.ActiveFrame()
		f.FocusID = c.Arg("id")
		return core.Next(s.WithActiveFrame(f))
	})
	s := core.NewState(core.Frame{ID: "home", Mode: "normal", FocusID: "page.in"})
	for i := 1; i <= depth; i++ {
		s = h.stack.Push(s, modal.NewContent(modal.ContentSpec{
			ID: fmt.Sprintf("m%d", i), Mode: fmt.Sprintf("m%d", i), WidthPct: 40, HeightPct: 40,
			Children: []ui.ViewNode{
				{Kind: ui.KindInput, ID: "a", Focusable: true},
				{Kind: ui.KindInput, ID: "b", Focusable: true},
			},
		}))
	}
	view := func(core.State) ui.ViewNode {
		kids := []ui.ViewNode{{Kind: ui.KindInput, ID: "page.in", Focusable: true}}
		kids = append(kids, h.stack.Views(80, 24, modal.StackUnderVisible)...)
		return ui.ViewNode{Kind: ui.KindVStack, ID: "page", Children: kids}
	}
	h.sh = otea.New(e, s, view, ui.Theme{})
	h.sh.W, h.sh.H = 80, 24
	h.sh.View()
	return h
}

func (h *trapHost) top() *modal.ContentModal { return h.stack.Top().(*modal.ContentModal) }

func (h *trapHost) below() *modal.ContentModal {
	ids := h.stack.IDs()
	return h.stack.Get(ids[len(ids)-2]).(*modal.ContentModal)
}

func (h *trapHost) send(ev core.Event) { h.sh.Update(ev) }

// requireTop asserts the invariant: the active frame's focus is inside the
// top overlay, the context chain's first overlay is the top one, and the
// engine's mode is the top modal's.
func (h *trapHost) requireTop(t *testing.T, step, wantFocus string) {
	t.Helper()
	top := h.top()
	focus := h.sh.State.ActiveFrame().FocusID
	if wantFocus != "" && focus != wantFocus {
		t.Errorf("%s: focus = %q, want %q", step, focus, wantFocus)
	}
	if focus != top.OverlayID() && !strings.HasPrefix(focus, top.OverlayID()+"/") {
		t.Errorf("%s: focus %q is outside the top overlay %q", step, focus, top.OverlayID())
	}
	chain := ui.ContextChain(h.sh.ViewFn(h.sh.State), focus, nil)
	i := slices.IndexFunc(chain, func(f core.ContextFrame) bool { return f.Scope == "trait.overlay" })
	if i < 0 || chain[i].NodeID != top.OverlayID() {
		t.Errorf("%s: first overlay of the chain = %+v, want %q", step, chain, top.OverlayID())
	}
	if mode := h.sh.Engine.Mode(h.sh.State); mode != top.Mode() {
		t.Errorf("%s: mode = %q, want the top's %q", step, mode, top.Mode())
	}
}

// TestFocusStaysInTopOverlay is the stacked-modal invariant: with two and
// three modals open, keys, a press on the lower modal, focus.to a lower
// node, a page handler writing the focus, and a pop all leave the focus,
// the context chain and the mode with the top modal.
func TestFocusStaysInTopOverlay(t *testing.T) {
	for _, depth := range []int{2, 3} {
		t.Run(fmt.Sprintf("depth%d", depth), func(t *testing.T) {
			h := newTrapHost(t, depth)
			for h.stack.Len() >= 2 {
				top, below := h.top(), h.below()
				h.requireTop(t, "open", top.NodeID("a"))

				h.send(core.KeyEvent{Key: "j", Text: "j"})
				h.requireTop(t, "key j", top.NodeID("b"))

				lr, tr := h.sh.State.Layout.Rects[below.OverlayID()], h.sh.State.Layout.Rects[top.OverlayID()]
				x, y := lr.X, lr.Y+lr.H/2
				if lr.W == 0 || x >= tr.X {
					t.Fatalf("lower overlay %+v is not drawn around the top %+v", lr, tr)
				}
				h.send(core.MouseEvent{X: x, Y: y, Button: "left", Action: "press"})
				h.requireTop(t, "press on the lower modal", top.NodeID("b"))
				if !slices.ContainsFunc(h.sh.LastTrace.Commands, func(c core.CommandTrace) bool { return c.Command.ID == core.CmdPointerOutside }) {
					t.Errorf("press behind the top overlay was not reported: %+v", h.sh.LastTrace.Commands)
				}

				h.send(core.CommandEvent{Command: core.Command{ID: core.CmdFocusTo, Args: map[string]any{"id": below.NodeID("a")}}})
				h.requireTop(t, "focus.to a lower node", top.NodeID("b"))

				h.send(core.CommandEvent{Command: core.Command{ID: cmdSteal, Args: map[string]any{"id": "page.in"}}})
				h.requireTop(t, "a handler writing a page focus", top.NodeID("b"))

				h.send(core.KeyEvent{Key: "esc"})
				if h.stack.Top() != modal.Modal(below) {
					t.Fatalf("esc did not pop to %s: top is %s", below.ID(), h.stack.Top().ID())
				}
			}
			h.requireTop(t, "after the last pop", "")
		})
	}
}
