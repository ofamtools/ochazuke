package tree

import (
	"slices"

	"ofam.dev/ochazuke/ui"
)

// Hoist command IDs handled by Model.HandleCommand.
const (
	CmdHoistIn    = "tree.hoist.in"
	CmdHoistOut   = "tree.hoist.out"
	CmdHoistClear = "tree.hoist.clear"
)

// Hoisted reports whether the tree is currently zoomed into a hoisted subtree.
func (m *Model) Hoisted() bool {
	return len(m.HoistStack) > 0
}

// HoistID returns the active hoisted node ID (top of HoistStack), or "" when not hoisted.
func (m *Model) HoistID() string {
	if len(m.HoistStack) == 0 {
		return ""
	}
	return m.HoistStack[len(m.HoistStack)-1]
}

// Hoist zooms the tree into the subtree rooted at id. It pushes id onto
// HoistStack, unfolds id so its children are immediately visible, preserves a
// valid selection inside the subtree (or selects id), and returns true if the
// hoist state changed.
func (m *Model) Hoist(id string) bool {
	if id == "" || id == m.HoistID() {
		return false
	}
	if _, _, _, _, ok := m.findNodeWithParent(id); !ok {
		return false
	}
	m.HoistStack = append(m.HoistStack, id)
	m.unfoldIDs(id)
	m.Clamp()
	return true
}

// Unhoist pops the top node from HoistStack and keeps the previously hoisted
// node selected in the parent view. Returns true if the hoist state changed.
func (m *Model) Unhoist() bool {
	if len(m.HoistStack) == 0 {
		return false
	}
	prev := m.HoistStack[len(m.HoistStack)-1]
	m.HoistStack = m.HoistStack[:len(m.HoistStack)-1]
	if len(m.HoistStack) == 0 {
		m.HoistStack = nil
	}
	if top := m.HoistID(); top != "" {
		m.unfoldIDs(top)
	}
	if !m.Reveal(prev) {
		m.Clamp()
	}
	return true
}

// UnhoistN pops n hoists (a count on tree.hoist.out), stopping at the
// full tree.
func (m *Model) UnhoistN(n int) {
	for range n {
		if !m.Unhoist() {
			return
		}
	}
}

// ClearHoist clears HoistStack and keeps the previously hoisted node selected
// in the full tree. Returns true if the hoist state changed.
func (m *Model) ClearHoist() bool {
	if len(m.HoistStack) == 0 {
		return false
	}
	prev := m.HoistStack[len(m.HoistStack)-1]
	m.HoistStack = nil
	if !m.Reveal(prev) {
		m.Clamp()
	}
	return true
}

// HoistPath returns the ancestor node path from the top-level root to the
// active hoisted node (inclusive), or nil when not hoisted.
func (m *Model) HoistPath() []Node {
	id := m.HoistID()
	if id == "" {
		return nil
	}
	var path []Node
	var walk func(ns []Node) bool
	walk = func(ns []Node) bool {
		for _, nd := range ns {
			if nd.ID == id {
				path = append(path, nd)
				return true
			}
			if walk(nd.Children) {
				path = append([]Node{nd}, path...)
				return true
			}
		}
		return false
	}
	if walk(m.Nodes) {
		return path
	}
	return nil
}

// HoistTrail is the trail a hoisted tree states, nil when not hoisted: the
// whole tree (TrailRoot; tree.hoist.clear), then every node of HoistPath.
// A node on HoistStack goes back with tree.hoist.out and the count of
// hoists above it; an ancestor that was never hoisted with tree.hoist.in
// {id}. The last crumb is the hoisted node.
func (m *Model) HoistTrail() []ui.Crumb {
	path := m.HoistPath()
	if len(path) == 0 {
		return nil
	}
	root := ui.Crumb{Label: m.TrailRoot, Command: CmdHoistClear}
	if root.Label == "" {
		root.Icon = "⌂"
	}
	out := []ui.Crumb{root}
	for _, nd := range path {
		c := ui.Crumb{Label: nd.Label, Icon: nd.Icon, Ref: nd.Ref}
		switch at := slices.Index(m.HoistStack, nd.ID); {
		case nd.ID == m.HoistID():
		case at >= 0:
			c.Command, c.Count = CmdHoistOut, len(m.HoistStack)-1-at
		default:
			c.Command, c.Args = CmdHoistIn, map[string]any{"id": nd.ID}
		}
		out = append(out, c)
	}
	return out
}

// ResetFoldInit clears the one-shot DefaultFolded initialization guard so the
// next non-empty SetNodes re-applies DefaultFolded.
func (m *Model) ResetFoldInit() {
	m.foldInitialized = false
}

// activeRoots returns the projected root slice: the single hoisted node when
// hoisted, or m.Nodes otherwise.
func (m *Model) activeRoots() []Node {
	if id := m.HoistID(); id != "" {
		if nd, _, _, _, ok := m.findNodeWithParent(id); ok {
			return []Node{*nd}
		}
	}
	return m.Nodes
}

func (m *Model) hoistLabel() string {
	if id := m.HoistID(); id != "" {
		if nd, _, _, _, ok := m.findNodeWithParent(id); ok {
			return nd.Label
		}
	}
	return ""
}

func (m *Model) pruneHoistStack(presentIDs []string) {
	if len(m.HoistStack) == 0 {
		return
	}
	present := make(map[string]bool, len(presentIDs))
	for _, id := range presentIDs {
		present[id] = true
	}
	kept := m.HoistStack[:0]
	for _, id := range m.HoistStack {
		if present[id] {
			kept = append(kept, id)
		}
	}
	if len(kept) == 0 {
		m.HoistStack = nil
	} else {
		m.HoistStack = kept
	}
}

func pathIn(ns []Node, id string) []string {
	if id == "" {
		return nil
	}
	var path []string
	var walk func(ns []Node) bool
	walk = func(ns []Node) bool {
		for _, nd := range ns {
			if nd.ID == id {
				path = append(path, nd.ID)
				return true
			}
			if walk(nd.Children) {
				path = append([]string{nd.ID}, path...)
				return true
			}
		}
		return false
	}
	if walk(ns) {
		return path
	}
	return nil
}
