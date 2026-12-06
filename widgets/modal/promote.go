package modal

import (
	"maps"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/layout"
	"ofam.dev/ochazuke/ui"
)

// CmdTab moves the top modal's contents into a page tab: the stack answers
// it for any modal that does not handle it itself with Result.Detach, and
// the host takes the modal off the stack (Detach, without closing it) and
// draws the same modal as a page body (Docked), where it keeps its state,
// its keys and its actions after the overlay is gone.
const CmdTab = "modal.tab"

// HandleTop offers cmd to the top modal. CmdTab, when the modal does not
// handle it itself, comes back as Result{Handled, Detach} for every modal
// kind, so the host promotes any modal the same way.
func (st *Stack) HandleTop(cmd core.Command) Result {
	top := st.Top()
	if top == nil {
		return Result{}
	}
	res := top.Handle(cmd)
	if !res.Handled && cmd.ID == CmdTab {
		return Result{Handled: true, Detach: true}
	}
	return res
}

// Detach removes the top modal and its frame from s.Modals without closing
// it (OnClose is not called), re-syncs the remaining frames (Sync), and
// returns it so the host can show it elsewhere, such as in a page tab.
func (st *Stack) Detach(s core.State) (core.State, Modal) {
	if st == nil || len(st.modals) == 0 {
		return s, nil
	}
	last := len(st.modals) - 1
	top := st.modals[last]
	st.modals = st.modals[:last]
	return st.Sync(removeModalFrame(s, top.ID())), top
}

// Docked turns a modal's overlay into a page body: the same node (ID,
// scope, title, badges, facts, children) as a bordered panel that fills
// the page, without the overlay's size props. A host draws a promoted
// modal's View through it, so the page shows exactly what the modal did.
func Docked(ov ui.ViewNode) ui.ViewNode {
	ov.Kind = ui.KindPanel
	ov.Border = true
	ov.Box = layout.Constraints{Flex: 1}
	if len(ov.Props) > 0 {
		props := maps.Clone(ov.Props)
		delete(props, "widthPct")
		delete(props, "heightPct")
		delete(props, "borderToken")
		ov.Props = props
	}
	return ov
}
