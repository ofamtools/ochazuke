package tree

import (
	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/traits"
)

// cursorRows clamps the selection and returns the visible rows with the
// selected row's index in them (0 when nothing is selected).
func (m *Model) cursorRows() ([]VisibleRow, int) {
	m.Clamp()
	rows := m.Flatten()
	for i, r := range rows {
		if !r.Draft && r.ID == m.SelectedID {
			return rows, i
		}
	}
	return rows, 0
}

var _ traits.Navigable = (*Model)(nil)

// HandleMotion implements traits.Navigable: motion.scroll.* move the drawn
// window (scrollVisual), the other viewport motions go through
// traits.ViewportStep and the object motions (`}`/`{`, motion.object.*,
// motion.same.*) through traits.MotionStep. HandleCommand routes these
// commands here.
func (m *Model) HandleMotion(cmd core.Command) bool {
	rows, curIdx := m.cursorRows()
	ps := max(m.PageSize, 1)
	moveToIdx := func(to int) {
		if len(rows) == 0 {
			return
		}
		m.SelectedID = rows[max(0, min(to, len(rows)-1))].ID
		m.Clamp()
	}
	if cmd.ID == "motion.scroll.down" || cmd.ID == "motion.scroll.up" {
		m.scrollVisual(rows, curIdx, ps, cmd)
		return true
	}
	if next, _, handled := traits.ViewportStep(traits.ViewportState{Cursor: curIdx, Total: len(rows), Height: ps}, m.viewportConfig(), cmd); handled {
		moveToIdx(next.Cursor)
		return true
	}
	return m.stepMotion(rows, curIdx, moveToIdx, cmd)
}

// motionEdgeFacts are the block edge facts of the selected row.
func (m *Model) motionEdgeFacts(rows []VisibleRow, curIdx int) map[string]any {
	return traits.MotionEdgeFacts(rowMotionNodes(rows), curIdx, motionConfig)
}
