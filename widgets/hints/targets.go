package hints

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/layout"
	"ofam.dev/ochazuke/ui"
)

// Target kinds produced by TargetsFromView.
const (
	// KindContainer is a titled panel, card, bordered node or modal that
	// holds focus stops. A pick focuses the stop inside it that has the
	// focus, else its first one.
	KindContainer = "container"
	// KindFocus is a focus stop (layout.Solved.FocusOrder). A pick focuses it.
	KindFocus = "focus"
	// KindItem is a row, entry or field drawn inside a focus stop
	// (layout.Solved.Items). A pick focuses the stop and moves its cursor
	// onto the item.
	KindItem = "item"
)

// TargetsFromView returns one target for every focusable thing drawn on
// screen, in reading order (top to bottom, then left to right), with labels
// assigned: every titled container that holds focus stops, every focus stop,
// and every row, entry or field a focus stop drew. It is one walk over the
// view tree and its solved geometry; a component adds targets by being a
// focus stop or by drawing items (layout.Solved.Items), never by name.
//
// A focus stop that holds other focus stops and has no title of its own (a
// scroll or stack wrapper) is reached through what it holds. When two
// targets would put their label on the same cell, the deeper one keeps it.
// focusID is the current focus, so picking a container that already holds
// the focus keeps it where it is.
func TargetsFromView(tree ui.ViewNode, solved layout.Solved, focusID string) []Target {
	w := viewWalk{solved: solved, focusID: focusID, order: map[string]int{}}
	for i, id := range solved.FocusOrder {
		if id != "" && !ui.IsSyntheticID(id) {
			w.order[id] = i
		}
	}
	w.walk(&tree, walkScope{}, 0)
	return AssignLabels(w.result(), DefaultAlphabet)
}

type walkScope struct {
	place     string // title of the nearest titled container
	container string // outermost titled container in this layer
}

type depthTarget struct {
	Target
	depth int
}

type viewWalk struct {
	solved  layout.Solved
	focusID string
	order   map[string]int // focus stop -> position in FocusOrder
	out     []depthTarget
}

// titledContainer reports whether n draws a title on a frame of its own.
func titledContainer(n *ui.ViewNode) bool {
	if strings.TrimSpace(n.Title) == "" {
		return false
	}
	return n.Border || n.Kind == ui.KindPanel || n.Kind == ui.KindCard || n.Kind == ui.KindOverlay
}

// walk visits n and returns the leaf focus stops (stops holding no other
// stop) in its subtree.
func (w *viewWalk) walk(n *ui.ViewNode, sc walkScope, depth int) []string {
	own := sc
	if n.Kind == ui.KindOverlay {
		own.container = ""
	}
	inner := own
	titled := titledContainer(n) && n.ID != ""
	if titled {
		inner.place = strings.TrimSpace(n.Title)
		if inner.container == "" {
			inner.container = n.ID
		}
	}
	var leaves []string
	for i := range n.Children {
		leaves = append(leaves, w.walk(&n.Children[i], inner, depth+1)...)
	}
	_, isStop := w.order[n.ID]
	switch {
	case len(leaves) > 0 && titled:
		w.addContainer(n, own, leaves, isStop, depth)
	case len(leaves) > 0:
		// An untitled wrapper: reached through the stops it holds.
	case isStop:
		w.addStop(n, own, depth)
		leaves = []string{n.ID}
	}
	return leaves
}

// anchor is where a node's label goes: on its top frame line, just past the
// corner, when it draws a frame; else its first cell.
func (w *viewWalk) anchor(n *ui.ViewNode) (layout.Rect, bool) {
	r, ok := w.solved.Rects[n.ID]
	if !ok || r.W <= 0 || r.H <= 0 {
		return layout.Rect{}, false
	}
	if titledContainer(n) && r.W > 1 {
		r.X, r.W = r.X+1, r.W-1
	}
	return r, true
}

func (w *viewWalk) addContainer(n *ui.ViewNode, sc walkScope, leaves []string, isStop bool, depth int) {
	r, ok := w.anchor(n)
	if !ok {
		return
	}
	owner := n.ID
	if !isStop {
		owner = w.pickLeaf(leaves)
	}
	w.out = append(w.out, depthTarget{depth: depth, Target: Target{
		ID: n.ID, Rect: r, Kind: KindContainer, Value: strings.TrimSpace(n.Title),
		Owner: owner, Place: sc.place, Container: sc.container,
	}})
}

// pickLeaf returns the stop among leaves that has the focus, else the first
// of them in focus order.
func (w *viewWalk) pickLeaf(leaves []string) string {
	best := leaves[0]
	for _, id := range leaves {
		if id == w.focusID {
			return id
		}
		if w.order[id] < w.order[best] {
			best = id
		}
	}
	return best
}

func (w *viewWalk) addStop(n *ui.ViewNode, sc walkScope, depth int) {
	if r, ok := w.anchor(n); ok {
		name, place := nodeName(n), sc.place
		if name == "" {
			name, place = place, ""
		}
		if name == "" {
			name = n.ID
		}
		w.out = append(w.out, depthTarget{depth: depth, Target: Target{
			ID: n.ID, Rect: r, Kind: KindFocus, Value: name,
			Owner: n.ID, Place: place, Container: sc.container,
		}})
	}
	set, ok := w.solved.Items[n.ID]
	if !ok {
		return
	}
	place := sc.place
	if t := strings.TrimSpace(n.Title); t != "" {
		place = t
	}
	for _, it := range set.Items {
		w.out = append(w.out, depthTarget{depth: depth + 1, Target: Target{
			ID: n.ID + "#" + strconv.Itoa(it.Index), Rect: it.Rect, Kind: KindItem, Value: it.Text,
			Owner: n.ID, Index: it.Index, Cursor: set.Cursor, Place: place, Container: sc.container,
		}})
	}
}

// nodeName is a node's own name: its title, else the first line of its
// text; "" when it has neither (the walk then names it after its place).
func nodeName(n *ui.ViewNode) string {
	if t := strings.TrimSpace(n.Title); t != "" {
		return t
	}
	for _, key := range []string{"text", "label", "value"} {
		if s, ok := n.Props[key].(string); ok && strings.TrimSpace(s) != "" {
			first, _, _ := strings.Cut(strings.TrimSpace(s), "\n")
			return first
		}
	}
	return ""
}

// result drops targets whose label cell a deeper target also claims and
// sorts the rest in reading order.
func (w *viewWalk) result() []Target {
	type cell struct{ x, y int }
	keep := map[cell]int{}
	for i, t := range w.out {
		c := cell{t.Rect.X, t.Rect.Y}
		if j, ok := keep[c]; !ok || t.depth >= w.out[j].depth {
			keep[c] = i
		}
	}
	idx := make([]int, 0, len(keep))
	for _, i := range keep {
		idx = append(idx, i)
	}
	slices.SortFunc(idx, func(a, b int) int {
		ra, rb := w.out[a].Rect, w.out[b].Rect
		return cmp.Or(cmp.Compare(ra.Y, rb.Y), cmp.Compare(ra.X, rb.X), cmp.Compare(a, b))
	})
	out := make([]Target, len(idx))
	for i, j := range idx {
		out[i] = w.out[j].Target
	}
	return out
}

// Locate returns where t is drawn in solved: an item follows its owner's
// drawn item with the same index (rows move when a view redraws), any other
// target keeps its rect. ok is false when the item is no longer drawn.
func Locate(t Target, solved layout.Solved) (layout.Rect, bool) {
	if t.Kind != KindItem {
		return t.Rect, true
	}
	for _, it := range solved.Items[t.Owner].Items {
		if it.Index == t.Index {
			return it.Rect, true
		}
	}
	return layout.Rect{}, false
}

// Steps returns the commands that move the focus onto t: ochazuke's focus.to
// on the stop it belongs to and, for an item, the motion that moves that
// stop's cursor onto it (motion.down or motion.up with a count, or
// motion.top first when the stop has no cursor). Apps run them through their
// own handlers, so every list moves the way its own motions move it.
func (t Target) Steps() []core.Command {
	id := t.Owner
	if id == "" {
		id = t.ID
	}
	out := []core.Command{{ID: core.CmdFocusTo, Args: map[string]any{"id": id}}}
	if t.Kind != KindItem {
		return out
	}
	from := t.Cursor
	if from < 0 {
		out = append(out, core.Command{ID: "motion.top"})
		from = 0
	}
	switch d := t.Index - from; {
	case d > 0:
		out = append(out, core.Command{ID: "motion.down", Count: d})
	case d < 0:
		out = append(out, core.Command{ID: "motion.up", Count: -d})
	}
	return out
}
