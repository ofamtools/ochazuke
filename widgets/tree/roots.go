package tree

import "ofam.dev/ochazuke/core"

// A selection over a tree can be read two ways: flat, every selected row
// (SelectedOrMarkedIDs), or as roots, the top-most selected nodes each with
// its whole subtree (SelectionRoots). Reading roots, a parent selected with
// any of its descendants counts once, and a folded parent brings the
// children it hides.

// Root is one top-most selected node with the IDs of every node below it,
// in pre-order, folded children included.
type Root struct {
	ID          string
	Ref         *core.Ref
	Descendants []string
}

// TopmostIDs reduces ids to the top-most ones in nodes: an id with an
// ancestor also in ids is dropped. The result is in pre-order of nodes. An
// id not found in nodes is dropped; a node whose id is not in ids is passed
// through, so its selected descendants can still be roots.
func TopmostIDs(nodes []Node, ids []string) []string {
	roots := RootsOf(nodes, ids)
	out := make([]string, len(roots))
	for i, r := range roots {
		out[i] = r.ID
	}
	return out
}

// RootsOf is TopmostIDs with each root's node ref and descendants.
func RootsOf(nodes []Node, ids []string) []Root {
	want := make(map[string]bool, len(ids))
	for _, id := range ids {
		if id != "" {
			want[id] = true
		}
	}
	if len(want) == 0 {
		return nil
	}
	var out []Root
	var walk func(ns []Node)
	walk = func(ns []Node) {
		for _, nd := range ns {
			if want[nd.ID] {
				out = append(out, Root{ID: nd.ID, Ref: nd.Ref, Descendants: collectNodeIDs(nd.Children, false)})
				continue
			}
			walk(nd.Children)
		}
	}
	walk(nodes)
	return out
}

// SubtreeIDs returns the IDs of every node below id in pre-order, folded
// children included; nil when id is not in the tree or has no children.
func (m *Model) SubtreeIDs(id string) []string {
	for _, r := range RootsOf(m.Nodes, []string{id}) {
		return r.Descendants
	}
	return nil
}

// SelectedIDs returns every selected node ID: the active visual range
// together with the marks, the range first in drawing order, then marks
// outside it in pre-order. It is nil when nothing is marked and no range
// is active; the focused row is not a selection here.
func (m *Model) SelectedIDs() []string {
	var out []string
	seen := map[string]bool{}
	add := func(ids []string) {
		for _, id := range ids {
			if id != "" && !seen[id] {
				seen[id] = true
				out = append(out, id)
			}
		}
	}
	if m.VisualActive {
		add(m.VisualIDs())
	}
	add(m.MarkedIDs())
	return out
}

// SelectionRoots reads the selection as roots: the top-most nodes of
// SelectedIDs, else the focused row, each with its subtree.
func (m *Model) SelectionRoots() []Root {
	ids := m.SelectedIDs()
	if len(ids) == 0 {
		if row, ok := m.Focused(); ok && !row.Draft && row.ID != "" {
			ids = []string{row.ID}
		}
	}
	return RootsOf(m.Nodes, ids)
}
