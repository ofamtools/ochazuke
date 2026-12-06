package layout

// FocusTrap is the topmost isolation boundary that traps the focus in a
// solved frame: an open modal, or any node a view marks as a trap. While
// Active, the focus belongs inside it: focus moves, focus.to and mouse
// presses keep to Inside, and a press behind it is reported instead of
// moving the focus.
type FocusTrap struct {
	// Active is true when the frame has a trapping boundary.
	Active bool `json:"active"`
	// ID is the boundary node's ID ("" when it has none).
	ID string `json:"id,omitempty"`
	// Inside holds every node ID in the boundary's subtree, and every
	// hit-test ID (real or synthetic) drawn as part of it.
	Inside map[string]bool `json:"inside,omitempty"`
	// Above holds the hit-test IDs drawn after the boundary and outside it
	// (toasts, hint lists): they lie on top of the trap, not behind it.
	Above map[string]bool `json:"above,omitempty"`
}

// Holds reports whether id may take the focus: always when no trap is
// active, else only when id is inside the trap.
func (t FocusTrap) Holds(id string) bool {
	return !t.Active || t.Inside[id]
}

// Behind reports whether the hit-test ID id lies behind an active trap:
// neither inside it nor drawn above it.
func (t FocusTrap) Behind(id string) bool {
	return t.Active && id != "" && !t.Inside[id] && !t.Above[id]
}

// HitIDs returns the hit-test IDs of the solved frame in painter's order
// (base content first, overlays bottom to top), the order HitTest searches
// in reverse.
func (s Solved) HitIDs() []string {
	out := make([]string, len(s.hits))
	for i, h := range s.hits {
		out[i] = h.id
	}
	return out
}
