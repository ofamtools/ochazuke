package modal

import (
	"slices"

	"ofam.dev/ochazuke/core"
)

// Stack maintains the active modal overlays and keeps core.State.Modals
// synchronized 1:1 using copy-on-write state transitions.
type Stack struct {
	modals []Modal

	// scrollOff is the margin SetScrollOff gave every modal (viewport.go);
	// hasScrollOff is false until it is called.
	scrollOff    int
	hasScrollOff bool

	// wrap is the list wrap SetWrap gave every modal (viewport.go);
	// hasWrap is false until it is called.
	wrap    bool
	hasWrap bool

	// pickerStart and pickerStartRules decide where a pushed picker's
	// focus starts (picker_start.go).
	pickerStart      string
	pickerStartRules []PickerStartRule

	// sizeRules and fixedSize are the host's size rows and fixed-size
	// policy (sizes.go).
	sizeRules []SizeRule
	fixedSize bool
}

// NewStack returns an empty modal Stack.
func NewStack() *Stack {
	return &Stack{}
}

// Len returns the number of active modals.
func (st *Stack) Len() int {
	if st == nil {
		return 0
	}
	return len(st.modals)
}

// Empty reports whether the stack has no modals.
func (st *Stack) Empty() bool {
	return st.Len() == 0
}

// Top returns the topmost modal, or nil when empty.
func (st *Stack) Top() Modal {
	if st == nil || len(st.modals) == 0 {
		return nil
	}
	return st.modals[len(st.modals)-1]
}

// Get returns the modal with the given ID, or nil when absent.
func (st *Stack) Get(id string) Modal {
	if st == nil || id == "" {
		return nil
	}
	for i := len(st.modals) - 1; i >= 0; i-- {
		if st.modals[i].ID() == id {
			return st.modals[i]
		}
	}
	return nil
}

// Has reports whether a modal with the given ID is on the stack.
func (st *Stack) Has(id string) bool {
	return st.Get(id) != nil
}

// IDs returns the IDs of all active modals in bottom-to-top order.
func (st *Stack) IDs() []string {
	if st == nil || len(st.modals) == 0 {
		return nil
	}
	out := make([]string, len(st.modals))
	for i, m := range st.modals {
		out[i] = m.ID()
	}
	return out
}

// Push adds m on top of the stack and appends its core.Frame to s.Modals.
// If a modal with the same ID already exists, the old modal is removed after
// calling old.OnClose(CloseCancel) before pushing m. Every modal frame is
// then re-synced from its modal (Sync).
func (st *Stack) Push(s core.State, m Modal) core.State {
	if st == nil || m == nil {
		return s
	}
	id := m.ID()
	if idx := st.indexOf(id); idx >= 0 {
		old := st.modals[idx]
		st.modals = slices.Delete(st.modals, idx, idx+1)
		s = removeModalFrame(s, id)
		old.OnClose(CloseCancel)
	}
	st.applyStored(m)
	st.modals = append(st.modals, m)
	return st.Sync(s)
}

// Pop removes the top modal, removes its frame from s.Modals, and calls
// OnClose(reason). The revealed modal's frame is re-synced (Sync).
func (st *Stack) Pop(s core.State, reason CloseReason) (core.State, Modal) {
	if st == nil || len(st.modals) == 0 {
		return s, nil
	}
	last := len(st.modals) - 1
	top := st.modals[last]
	st.modals = st.modals[:last]
	s = removeModalFrame(s, top.ID())
	top.OnClose(reason)
	return st.Sync(s), top
}

// Close removes the modal with the given ID, removes its frame from s.Modals,
// and calls OnClose(reason). The remaining frames are re-synced (Sync).
func (st *Stack) Close(s core.State, id string, reason CloseReason) (core.State, Modal) {
	if st == nil || id == "" {
		return s, nil
	}
	idx := st.indexOf(id)
	if idx < 0 {
		return s, nil
	}
	removed := st.modals[idx]
	st.modals = slices.Delete(st.modals, idx, idx+1)
	s = removeModalFrame(s, id)
	removed.OnClose(reason)
	return st.Sync(s), removed
}

// DropAll clears every modal from the stack, clears s.Modals, and invokes
// OnClose(CloseDropAll) on each removed modal in LIFO (top-to-bottom) order.
func (st *Stack) DropAll(s core.State) core.State {
	s.Modals = nil
	if st == nil || len(st.modals) == 0 {
		return s
	}
	removed := st.modals
	st.modals = nil
	for i := len(removed) - 1; i >= 0; i-- {
		removed[i].OnClose(CloseDropAll)
	}
	return s
}

// ApplyResult transitions the stack and core.State according to res:
//  1. If res.Close, pops the top modal with res.CloseReason.
//  2. If res.Push != nil, pushes res.Push.
//  3. Every modal frame is re-synced from its modal (Sync); when the
//     result neither closed nor pushed, res.Mode and res.FocusID, when set,
//     then override the top frame's.
func (st *Stack) ApplyResult(s core.State, res Result) core.State {
	if res.Close {
		s, _ = st.Pop(s, res.CloseReason)
	}
	if res.Push != nil {
		return st.Push(s, res.Push)
	}
	s = st.Sync(s)
	if res.Close {
		return s
	}
	return st.overrideTop(s, res.Mode, res.FocusID)
}

// SyncFrame re-syncs the modal frames from the stack; it is Sync, kept
// under its first name.
func (st *Stack) SyncFrame(s core.State) core.State {
	return st.Sync(s)
}

// Sync makes the stack the one source of truth for the modal frames: it
// rewrites s.Modals so the frames of the stack's modals come last, in stack
// order, each with its modal's Mode() and FocusID() (a frame's Data is
// kept). Frames of s.Modals that no stack modal owns (opened with the core
// modal.open command) stay first, in their order. The stack's Push, Pop,
// Close and ApplyResult call it; a host calls it after anything that may
// change a modal's focus or mode outside them (a draw that settles a
// ContentModal's focus, a settle step). It returns s unchanged when every
// frame already matches.
func (st *Stack) Sync(s core.State) core.State {
	if st == nil {
		return s
	}
	own := make(map[string]core.Frame, len(st.modals))
	var out []core.Frame
	for _, f := range s.Modals {
		if st.indexOf(f.ID) >= 0 {
			own[f.ID] = f
			continue
		}
		out = append(out, f)
	}
	for _, m := range st.modals {
		f, ok := own[m.ID()]
		if !ok {
			f = core.Frame{ID: m.ID(), Kind: core.FrameModal}
		}
		f.Mode, f.FocusID = m.Mode(), m.FocusID()
		out = append(out, f)
	}
	if sameFrames(s.Modals, out) {
		return s
	}
	s.Modals = out
	return s
}

// sameFrames reports whether a and b hold the same frames in the same order
// (Data is carried over by Sync, so it is not compared).
func sameFrames(a, b []core.Frame) bool {
	return slices.EqualFunc(a, b, func(x, y core.Frame) bool {
		return x.ID == y.ID && x.Kind == y.Kind && x.Mode == y.Mode && x.FocusID == y.FocusID
	})
}

// overrideTop writes mode and focusID, when set, into the top frame when it
// is the top modal's.
func (st *Stack) overrideTop(s core.State, mode, focusID string) core.State {
	top := st.Top()
	n := len(s.Modals)
	if top == nil || n == 0 || s.Modals[n-1].ID != top.ID() || (mode == "" && focusID == "") {
		return s
	}
	f := s.Modals[n-1]
	if mode != "" {
		f.Mode = mode
	}
	if focusID != "" {
		f.FocusID = focusID
	}
	if f.Mode == s.Modals[n-1].Mode && f.FocusID == s.Modals[n-1].FocusID {
		return s
	}
	s.Modals = slices.Clone(s.Modals)
	s.Modals[n-1] = f
	return s
}

func (st *Stack) indexOf(id string) int {
	for i := len(st.modals) - 1; i >= 0; i-- {
		if st.modals[i].ID() == id {
			return i
		}
	}
	return -1
}

func removeModalFrame(s core.State, id string) core.State {
	for i := len(s.Modals) - 1; i >= 0; i-- {
		if s.Modals[i].ID == id {
			next := slices.Delete(slices.Clone(s.Modals), i, i+1)
			if len(next) == 0 {
				s.Modals = nil
			} else {
				s.Modals = next
			}
			return s
		}
	}
	return s
}
