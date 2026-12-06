package ui

import "ofam.dev/ochazuke/layout"

// KeepFocusInTrap returns where the focus belongs in root under the one
// focus rule (see FocusTrap): focus itself when no boundary traps the focus
// or focus lies inside the trap; otherwise remembered when it is a
// focusable node of the trap, else the trap's first focusable node, else
// the trap's own ID. The bool reports whether the result differs from focus.
// An empty focus counts as outside the trap.
func KeepFocusInTrap(root ViewNode, focus, remembered string) (string, bool) {
	trap := FocusTrap(&root)
	if trap == nil || inTrap(trap, focus) {
		return focus, false
	}
	nodes := Focusables(root, nil)
	next := trap.ID
	if len(nodes) > 0 {
		next = nodes[0].ID
	}
	for _, n := range nodes {
		if remembered != "" && n.ID == remembered {
			next = remembered
			break
		}
	}
	if next == "" || next == focus {
		return focus, false
	}
	return next, true
}

// InFocusTrap reports whether id may hold the focus in root: true when no
// boundary traps the focus, else only for the trap and the nodes inside it.
func InFocusTrap(root ViewNode, id string) bool {
	trap := FocusTrap(&root)
	return trap == nil || inTrap(trap, id)
}

func inTrap(trap *ViewNode, id string) bool {
	return id != "" && (trap.ID == id || trap.Find(id) != nil)
}

// solvedTrap describes eff's focus trap for the solved frame: every node ID
// in the trap's subtree, and every hit-test ID classified as inside the trap
// or drawn above it (painter's order after the trap's first hit).
func solvedTrap(eff *ViewNode, solved layout.Solved) layout.FocusTrap {
	trap := FocusTrap(eff)
	if trap == nil {
		return layout.FocusTrap{}
	}
	t := layout.FocusTrap{Active: true, ID: trap.ID, Inside: map[string]bool{}, Above: map[string]bool{}}
	collectIDs(trap, t.Inside)
	first := -1
	for i, id := range solved.HitIDs() {
		if t.Inside[id] || t.Inside[OwnerID(*eff, id)] {
			t.Inside[id] = true
			if first < 0 {
				first = i
			}
			continue
		}
		if first >= 0 {
			t.Above[id] = true
		}
	}
	return t
}

func collectIDs(n *ViewNode, into map[string]bool) {
	if n.ID != "" {
		into[n.ID] = true
	}
	for i := range n.Children {
		collectIDs(&n.Children[i], into)
	}
}
