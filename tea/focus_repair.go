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

// keepFocusInTrap applies the one focus rule (ui.KeepFocusInTrap) to the
// active frame over tree: when a focus trap (the topmost open overlay) is
// drawn and the frame's focus lies outside it, the focus returns to the last
// focus the trap held (TrapFocus), else to its first focusable node. The
// Shell runs it before it builds the context chain and after each frame is
// drawn, so the chain, the facts and every focus-resolved handler belong to
// the top overlay whichever handler or posted function moved the focus. It
// reports whether the focus moved.
func (sh *Shell) keepFocusInTrap(tree ui.ViewNode) bool {
	trap := ui.FocusTrap(&tree)
	if trap == nil {
		return false
	}
	f := sh.State.ActiveFrame()
	next, moved := ui.KeepFocusInTrap(tree, f.FocusID, sh.TrapFocus[trap.ID])
	if moved {
		f.FocusID = next
		sh.State = sh.State.WithActiveFrame(f)
	}
	if sh.TrapFocus == nil {
		sh.TrapFocus = map[string]string{}
	}
	sh.TrapFocus[trap.ID] = next
	return moved
}
