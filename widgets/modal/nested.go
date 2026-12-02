package modal

import (
	"maps"
	"strings"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/ui"
)

// Nested layouts. Columns draws every level side by side, the outer levels
// with the unfocused border and the innermost with the focus border, so the
// focus border moves outward one column each time esc closes a level.
// Stack draws only the innermost level, under a breadcrumb title.
const (
	NestedLayoutColumns = "columns"
	NestedLayoutStack   = "stack"
)

// NestedOptions configures a NestedModal.
type NestedOptions struct {
	ID        string
	Scope     string
	Title     string // shown before the levels' breadcrumb
	Tone      string
	WidthPct  int    // default 80
	HeightPct int    // default 70
	Layout    string // NestedLayoutColumns (default) or NestedLayoutStack
	OnClose   func(reason CloseReason)
}

// NestedModal is one modal holding a stack of levels (pickers, forms or any
// Modal). A level that returns Result.Push opens the pushed modal as a new
// level inside this one; a level that returns Result.Close closes only
// itself, so esc walks out one level at a time and the modal closes when
// its last level does. Selecting inside a level never closes the levels
// under it. Keys go to the innermost level; its mode and focus are the
// modal's.
type NestedModal struct {
	opts         NestedOptions
	id           string
	scope        string
	levels       []Modal
	unwind       bool
	unwindReason CloseReason
}

// NewNested returns a NestedModal whose first level is root.
func NewNested(root Modal, opts NestedOptions) *NestedModal {
	id, scope, _ := resolveModalIdentity(opts.ID, opts.Scope, "", "nested", "", "")
	n := &NestedModal{opts: opts, id: id, scope: scope}
	if root != nil {
		n.levels = []Modal{root}
	}
	return n
}

// Push opens m as a new innermost level.
func (n *NestedModal) Push(m Modal) {
	if m != nil {
		n.levels = append(n.levels, m)
	}
}

// Levels returns the open levels, outermost first.
func (n *NestedModal) Levels() []Modal { return append([]Modal(nil), n.levels...) }

// Depth returns the number of open levels.
func (n *NestedModal) Depth() int { return len(n.levels) }

// Top returns the innermost level, or nil when none is open.
func (n *NestedModal) Top() Modal {
	if len(n.levels) == 0 {
		return nil
	}
	return n.levels[len(n.levels)-1]
}

// CloseAll asks the modal to close every level once the command being
// handled returns (a level's OnConfirm can call it to finish the whole
// stack in one step).
func (n *NestedModal) CloseAll(reason CloseReason) {
	n.unwind, n.unwindReason = true, reason
}

// ID returns the modal identifier.
func (n *NestedModal) ID() string { return n.id }

// Mode returns the innermost level's mode.
func (n *NestedModal) Mode() string {
	if top := n.Top(); top != nil {
		return top.Mode()
	}
	return ""
}

// Scope returns the modal overlay scope.
func (n *NestedModal) Scope() string { return n.scope }

// FocusID returns the innermost level's focus.
func (n *NestedModal) FocusID() string {
	if top := n.Top(); top != nil {
		return top.FocusID()
	}
	return ""
}

// Handle sends cmd to the innermost level and applies its Close and Push to
// the levels.
func (n *NestedModal) Handle(cmd core.Command) Result {
	top := n.Top()
	if top == nil {
		return Result{Handled: true, Close: true, CloseReason: CloseCancel}
	}
	return n.apply(top.Handle(cmd))
}

func (n *NestedModal) apply(res Result) Result {
	if !res.Handled {
		return res
	}
	moved := res.Close || res.Push != nil
	if res.Close {
		n.pop(res.CloseReason)
	}
	if res.Push != nil {
		n.Push(res.Push)
	}
	out := res
	out.Close, out.Push = false, nil
	if n.unwind || len(n.levels) == 0 {
		return n.closeAll(out, res.CloseReason)
	}
	if moved || out.Mode == "" {
		out.Mode = n.Mode()
	}
	if moved || out.FocusID == "" {
		out.FocusID = n.FocusID()
	}
	return out
}

// closeAll closes every level (a CloseAll request wins over reason) and
// turns out into the result that closes the modal.
func (n *NestedModal) closeAll(out Result, reason CloseReason) Result {
	if n.unwind {
		reason = n.unwindReason
	}
	n.unwind = false
	for len(n.levels) > 0 {
		n.pop(reason)
	}
	out.Close, out.CloseReason, out.Mode, out.FocusID = true, reason, "", ""
	return out
}

func (n *NestedModal) pop(reason CloseReason) {
	if len(n.levels) == 0 {
		return
	}
	last := len(n.levels) - 1
	top := n.levels[last]
	n.levels = n.levels[:last]
	top.OnClose(reason)
}

// OnClose closes every open level, innermost first, then runs the
// configured hook.
func (n *NestedModal) OnClose(reason CloseReason) {
	for len(n.levels) > 0 {
		n.pop(reason)
	}
	if n.opts.OnClose != nil {
		n.opts.OnClose(reason)
	}
}

// View draws the levels inside one overlay: side by side (columns) or only
// the innermost (stack), under a breadcrumb of the level titles. A level
// that is itself a NestedModal (a ref picker opened from a form) draws its
// own levels in line with these, so the stack reads as one row of columns.
func (n *NestedModal) View(w, h int) ui.ViewNode {
	panels := n.panels(w, h, true)
	crumbs := make([]string, 0, len(panels)+1)
	if n.opts.Title != "" {
		crumbs = append(crumbs, n.opts.Title)
	}
	for _, p := range panels {
		if p.Title != "" {
			crumbs = append(crumbs, p.Title)
		}
	}
	layout := n.opts.Layout
	if layout == "" {
		layout = NestedLayoutColumns
	}
	body := ui.ViewNode{ID: n.id + ".levels", Kind: ui.KindHStack, Gap: 1, Children: panels}
	if layout == NestedLayoutStack && len(panels) > 0 {
		body.Children = panels[len(panels)-1:]
	}
	frame := Frame{
		ID:        n.id,
		Scope:     n.scope,
		Title:     strings.Join(crumbs, " › "),
		Tone:      n.opts.Tone,
		WidthPct:  n.opts.WidthPct,
		HeightPct: n.opts.HeightPct,
		Facts:     map[string]any{"nestedDepth": len(panels), "nestedLayout": layout},
	}.WithDefaults(Frame{Title: n.id, WidthPct: 80, HeightPct: 70})
	return frame.Overlay(body)
}

// panels returns one panel per level, outermost first, splicing in the
// levels of a nested level. innermost marks whether n's last level is the
// innermost of the whole stack.
func (n *NestedModal) panels(w, h int, innermost bool) []ui.ViewNode {
	var out []ui.ViewNode
	last := len(n.levels) - 1
	for i, lv := range n.levels {
		if inner, ok := lv.(*NestedModal); ok {
			out = append(out, inner.panels(w, h, innermost && i == last)...)
			continue
		}
		out = append(out, levelPanel(lv.View(w, h), innermost && i == last))
	}
	return out
}

// levelPanel turns a level's overlay into a bordered panel inside the
// nested modal. The innermost level gets twice the room of the others.
func levelPanel(v ui.ViewNode, innermost bool) ui.ViewNode {
	v.Kind = ui.KindPanel
	v.Border = true
	if len(v.Props) > 0 {
		props := maps.Clone(v.Props)
		delete(props, "widthPct")
		delete(props, "heightPct")
		v.Props = props
	}
	v.Box.Flex = 1
	if innermost {
		v.Box.Flex = 2
	}
	return v
}
