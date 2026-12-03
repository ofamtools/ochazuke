package ui

import (
	"encoding/json"
	"hash/fnv"
	"maps"
	"strconv"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/layout"
	"ofam.dev/ochazuke/traits"
)

// The generic node adapter: a node drawn straight from view data, with no
// widget model behind it (a table or tree in dynamic ui.page JSON, a list on
// a Show page), still gets the motions of its traits. NodeTargets keeps one
// NodeTarget per such node, keyed by node ID; the target owns the cursor and
// viewport state, does the arithmetic with traits.ViewportStep and writes
// the result back into the node (its cursor prop, its "offset" prop while a
// scroll motion holds it, and the viewport facts). The kind table
// (KindTraits) says which prop is the cursor and which holds the items, so
// no kind is named in code.
//
// A host's motion loop, once per frame:
//
//	root = targets.Bind(root, focusID, registry) // after registering widget models
//	frame, solved := renderer.Render(root, theme, focusID, w, h)
//	targets.Observe(solved)
//	// on a motion command:
//	registry.Dispatch(ui.TargetPath(root, focusID), cmd)

// NodeTarget is the traits.Navigable of one adapted node.
type NodeTarget struct {
	ID     string
	Kind   string
	Traits []string
	State  traits.ViewportState
	Config traits.ViewportConfig

	spec       KindSpec
	hold       bool // write State.Offset into the node
	input      int  // the host's cursor prop at the last sync; -2 before the first, -1 when absent
	hostHeight bool // the host set the height (SetViewportHeight)
}

// HandleMotion applies a motion command of the target's traits through
// traits.ViewportStep. A scroll motion (motion.scroll.*), or any motion of
// an offset-mode target, holds the new offset until the next cursor motion
// (cursor mode) or the next focus change (offset mode).
func (t *NodeTarget) HandleMotion(cmd core.Command) bool {
	if !traits.TraitsHandle(t.Traits, cmd.ID) {
		return false
	}
	next, _, handled := traits.ViewportStep(t.State, t.Config, cmd)
	if !handled {
		return false
	}
	t.State = next
	t.hold = t.Config.Mode == traits.ViewportModeOffset || cmd.ID == "motion.scroll.down" || cmd.ID == "motion.scroll.up"
	return true
}

// Facts returns the target's viewport facts (traits.ViewportFacts).
func (t *NodeTarget) Facts() map[string]any {
	return traits.ViewportFacts(t.State, t.Config)
}

// SetScrollOff sets the margin kept around the cursor.
func (t *NodeTarget) SetScrollOff(n int) { t.Config.ScrollOff = max(0, n) }

// SetViewportHeight sets the height used for half-page and page motions;
// Observe stops reading it from the frame.
func (t *NodeTarget) SetViewportHeight(h int) {
	if h > 0 {
		t.State.Height, t.hostHeight = h, true
	}
}

// sync reads the node's item count and, when the host's cursor prop differs
// from the one it gave last time (the host moved the cursor itself), its
// cursor.
func (t *NodeTarget) sync(n *ViewNode) {
	t.Kind, t.Traits = n.Kind, n.EffectiveTraits()
	if t.Config.Mode == traits.ViewportModeOffset {
		return
	}
	t.State.Total = countItems(n.Props[t.spec.Items], t.spec)
	cur, ok := n.propInt(t.spec.Cursor)
	if !ok {
		cur = -1
	}
	if cur != t.input {
		if ok {
			t.State.Cursor = cur
		}
		t.input = cur
	}
	t.State = traits.ViewportClamp(t.State, t.Config)
}

// write puts the target's state into n (fresh Props and Facts maps, so the
// caller's maps are never changed) and returns a stamp of what it wrote.
func (t *NodeTarget) write(n *ViewNode) uint64 {
	props := maps.Clone(n.Props)
	if props == nil {
		props = map[string]any{}
	}
	if t.spec.Cursor != "" {
		props[t.spec.Cursor] = t.State.Cursor
	}
	if t.hold && (t.State.Height > 0 || t.Config.Mode == traits.ViewportModeOffset) {
		props["offset"] = t.State.Offset
	}
	n.Props = props
	n.Facts = traits.MergeFacts(maps.Clone(n.Facts), t.Facts())
	return stamp(n.CacheKey, t.State.Cursor, t.State.Offset, boolInt(t.hold))
}

// NodeTargets is the set of adapted nodes, keyed by node ID.
type NodeTargets struct {
	// ScrollOff is the margin new targets keep around the cursor; a host
	// sets it to its Renderer.ScrollOff.
	ScrollOff int

	targets map[string]*NodeTarget
	focus   string
}

// NewNodeTargets returns an empty NodeTargets.
func NewNodeTargets() *NodeTargets { return &NodeTargets{targets: map[string]*NodeTarget{}} }

// Get returns the target of node id, or nil.
func (s *NodeTargets) Get(id string) *NodeTarget {
	if s == nil {
		return nil
	}
	return s.targets[id]
}

// Bind adapts every node of root that has an ID, a kind with a cursor or
// offset row in KindTraits, at least one trait (EffectiveTraits), and no
// other target in reg (register widget models first: a widget owns its
// node). It writes each target's state into a copy of its node, registers
// the target in reg (when reg is set) and returns the new root; root itself
// is not changed. Targets of nodes no longer in root are dropped. A focus
// change releases the held offset of offset-mode targets.
func (s *NodeTargets) Bind(root ViewNode, focusID string, reg *traits.TargetRegistry) ViewNode {
	if s.targets == nil {
		s.targets = map[string]*NodeTarget{}
	}
	if focusID != s.focus {
		for _, t := range s.targets {
			if t.Config.Mode == traits.ViewportModeOffset {
				t.hold = false
			}
		}
		s.focus = focusID
	}
	seen := map[string]bool{}
	out, _ := s.bind(root, reg, seen)
	for id, t := range s.targets {
		if !seen[id] {
			if reg != nil && reg.Get(id) == t {
				reg.Unregister(id)
			}
			delete(s.targets, id)
		}
	}
	return out
}

func (s *NodeTargets) bind(n ViewNode, reg *traits.TargetRegistry, seen map[string]bool) (ViewNode, uint64) {
	var mark uint64
	if t := s.adapt(&n, reg); t != nil {
		seen[n.ID] = true
		t.sync(&n)
		mark = t.write(&n)
		if reg != nil {
			reg.Register(n.ID, t)
		}
	}
	var kids []ViewNode
	for i := range n.Children {
		c, m := s.bind(n.Children[i], reg, seen)
		if m == 0 {
			continue
		}
		if kids == nil {
			kids = append([]ViewNode(nil), n.Children...)
		}
		kids[i] = c
		mark = stamp(mark, int(m), int(m>>32))
	}
	if kids != nil {
		n.Children = kids
	}
	if mark != 0 && n.CacheKey != 0 {
		n.CacheKey = stamp(n.CacheKey, int(mark), int(mark>>32))
	}
	return n, mark
}

// adapt returns n's target, creating it, or nil when n is not adapted.
func (s *NodeTargets) adapt(n *ViewNode, reg *traits.TargetRegistry) *NodeTarget {
	if n.ID == "" || IsSyntheticID(n.ID) || len(n.EffectiveTraits()) == 0 {
		return nil
	}
	spec, ok := KindTraits[n.Kind]
	if !ok || (spec.Cursor == "" && spec.Mode != traits.ViewportModeOffset) {
		return nil
	}
	t := s.targets[n.ID]
	if owner := reg.Get(n.ID); owner != nil && owner != traits.Navigable(t) {
		return nil
	}
	if t == nil || t.Kind != n.Kind {
		t = &NodeTarget{ID: n.ID, Kind: n.Kind, input: -2}
		t.Config = traits.ViewportConfig{ScrollOff: s.ScrollOff, Mode: spec.Mode}
		s.targets[n.ID] = t
	}
	t.spec = spec
	return t
}

// Observe reads what the last Render drew: each cursor-mode target's drawn
// offset and visible rows (layout.Solved.Items), and each offset-mode
// target's scroll geometry (layout.Solved.Scrolls).
func (s *NodeTargets) Observe(solved layout.Solved) {
	if s == nil {
		return
	}
	for id, t := range s.targets {
		if t.Config.Mode == traits.ViewportModeOffset {
			if sc, ok := solved.Scrolls[id]; ok {
				t.State.Offset, t.State.Total, t.State.Height = sc.Offset, sc.ContentH, sc.ViewH
			}
			continue
		}
		set, ok := solved.Items[id]
		if !ok || len(set.Items) == 0 {
			continue
		}
		t.State.Offset = set.Items[0].Index
		if !t.hostHeight {
			t.State.Height = set.Items[len(set.Items)-1].Index - set.Items[0].Index + 1
		}
	}
}

// TargetPath returns the IDs from the focused node up to root (innermost
// first, empty IDs skipped), stopping after the first isolation boundary as
// ContextChain does: the order traits.TargetRegistry.Dispatch offers a
// motion in.
func TargetPath(root ViewNode, focusID string) []string {
	var out []string
	for _, n := range root.Ancestors(focusID) {
		if n.ID != "" {
			out = append(out, n.ID)
		}
		if n.Isolates() {
			break
		}
	}
	return out
}

// countItems counts the items of a list prop: its length, or, when the kind
// names a Children key, every item plus the items of each open item's
// children.
func countItems(v any, spec KindSpec) int {
	if spec.Children == "" {
		return len(toSlice(v))
	}
	list := toSlice(v)
	if len(list) > 0 {
		if _, isMap := list[0].(map[string]any); !isMap {
			list = jsonList(v)
		}
	}
	n := 0
	for _, e := range list {
		n++
		m, _ := e.(map[string]any)
		if open, ok := m[spec.Open]; spec.Open != "" && ok && open != true && open != nil {
			continue
		}
		n += countItems(m[spec.Children], spec)
	}
	return n
}

// jsonList returns v as JSON values (a []any of map[string]any items).
func jsonList(v any) []any {
	data, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	var out []any
	if json.Unmarshal(data, &out) != nil {
		return nil
	}
	return out
}

func stamp(seed uint64, vals ...int) uint64 {
	h := fnv.New64a()
	h.Write([]byte(strconv.FormatUint(seed, 16)))
	for _, v := range vals {
		h.Write([]byte{0})
		h.Write([]byte(strconv.Itoa(v)))
	}
	return h.Sum64() | 1
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
