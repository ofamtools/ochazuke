package otea

import "ofam.dev/ochazuke/ui"

// removedFocusNeighbor reports where the focus goes when the focused node left
// the view tree between two frames: the nearest node of the previous frame's
// focus order that is still focusable, looking forward first (the row that
// took the removed row's place), then backward. It reports false when the
// focus is still in the tree, was not focusable on the previous frame (a
// newly set focus, a page switch, a modal), nothing survived, or
// KeepRemovedFocus is set.
func (sh *Shell) removedFocusNeighbor(tree ui.ViewNode, prevOrder, order []string) (string, bool) {
	focus := sh.State.ActiveFrame().FocusID
	if sh.KeepRemovedFocus || focus == "" || tree.Find(focus) != nil {
		return "", false
	}
	at := -1
	for i, id := range prevOrder {
		if id == focus {
			at = i
			break
		}
	}
	if at < 0 {
		return "", false
	}
	now := make(map[string]bool, len(order))
	for _, id := range order {
		now[id] = true
	}
	for i := at + 1; i < len(prevOrder); i++ {
		if now[prevOrder[i]] {
			return prevOrder[i], true
		}
	}
	for i := at - 1; i >= 0; i-- {
		if now[prevOrder[i]] {
			return prevOrder[i], true
		}
	}
	return "", false
}
