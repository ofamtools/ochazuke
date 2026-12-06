package ui

import "slices"

// FocusNode is one focusable node of a tree and the focus region it sits in.
type FocusNode struct {
	ID     string
	Region string // ID of the nearest enclosing region root; "" when none
}

// Focusables returns root's focusable nodes (Focusable with a non-empty ID)
// in drawing order, each with its focus region. A region starts at a node
// whose ID is in regionRoots or whose "focusRegion" fact is true.
//
// The focus is trapped by the topmost trapping isolation boundary (see
// FocusTrap): only nodes inside it are returned, so nothing behind an open
// overlay can take the focus. With no trapping boundary, every focusable
// node outside the boundaries is returned.
func Focusables(root ViewNode, regionRoots []string) []FocusNode {
	var out []FocusNode
	if trap := FocusTrap(&root); trap != nil {
		collectFocusables(trap, trap, "", regionRoots, &out)
		return out
	}
	collectFocusables(&root, nil, "", regionRoots, &out)
	return out
}

// FactTrapFocus is the node fact that makes an isolation boundary trap the
// focus even when it holds nothing focusable (a modal showing only text):
// the focus then rests on the boundary itself, never on what lies behind it.
const FactTrapFocus = "trapFocus"

// FocusTrap returns the topmost trapping isolation boundary in n's tree:
// the last boundary in drawing order (see Isolates) that holds a focusable
// node or sets the FactTrapFocus fact, or nil. A boundary with neither (a
// toast, a hint list) traps nothing. It is the one rule for where the focus
// may be: Focusables, KeepFocusInTrap, the Shell and, through the solved
// layout (layout.Solved.Trap), the engine's focus commands and mouse all
// use it.
func FocusTrap(n *ViewNode) *ViewNode {
	for i := len(n.Children) - 1; i >= 0; i-- {
		if trap := FocusTrap(&n.Children[i]); trap != nil {
			return trap
		}
	}
	if n.Isolates() && (n.Facts[FactTrapFocus] == true || hasFocusable(n)) {
		return n
	}
	return nil
}

func hasFocusable(n *ViewNode) bool {
	if n.Focusable && n.ID != "" {
		return true
	}
	for i := range n.Children {
		if hasFocusable(&n.Children[i]) {
			return true
		}
	}
	return false
}

// collectFocusables appends n's focusable nodes in drawing order. It does
// not descend into an isolation boundary other than within, the one being
// walked.
func collectFocusables(n, within *ViewNode, region string, regionRoots []string, out *[]FocusNode) {
	if n.Isolates() && n != within {
		return
	}
	if n.ID != "" && (slices.Contains(regionRoots, n.ID) || n.Facts["focusRegion"] == true) {
		region = n.ID
	}
	if n.Focusable && n.ID != "" {
		*out = append(*out, FocusNode{ID: n.ID, Region: region})
	}
	for i := range n.Children {
		collectFocusables(&n.Children[i], within, region, regionRoots, out)
	}
}

// PrefixNodeIDs prepends prefix to every non-empty node ID in n's subtree,
// so a container can host any content without its IDs meeting the IDs of
// the tree around it. It copies each Children slice before writing, so a
// tree that shares children with the caller's is left as it was.
func PrefixNodeIDs(n *ViewNode, prefix string) {
	if n == nil || prefix == "" {
		return
	}
	if n.ID != "" {
		n.ID = prefix + n.ID
	}
	n.Children = slices.Clone(n.Children)
	for i := range n.Children {
		PrefixNodeIDs(&n.Children[i], prefix)
	}
}
