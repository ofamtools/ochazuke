package table

import (
	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/traits"
)

var _ traits.Navigable = (*Model)(nil)

// HandleMotion implements traits.Navigable: the ten viewport motions through
// traits.ViewportStep, the object motions (`}`/`{`, motion.object.*) through
// traits.MotionStep, and motion.left/right between cells when CellSelect is
// on. HandleCommand routes these commands here.
func (m *Model) HandleMotion(cmd core.Command) bool {
	items := m.Items()
	m.clamp(len(items))
	if next, _, handled := traits.ViewportStep(m.viewportState(len(items)), m.viewportConfig(), cmd); handled {
		m.SelectedIdx, m.Offset = next.Cursor, next.Offset
		return true
	}
	if m.stepMotion(items, cmd) {
		return true
	}
	if (cmd.ID != "motion.left" && cmd.ID != "motion.right") || !m.CellSelect {
		return false
	}
	if len(m.Columns) > 0 {
		d := cmd.Times()
		if cmd.ID == "motion.left" {
			d = -d
		}
		m.SelectedCol = max(0, min(m.SelectedCol+d, len(m.Columns)-1))
	}
	return true
}

// motionEdgeFacts are the block edge facts of the selected item.
func (m *Model) motionEdgeFacts(items []Item) map[string]any {
	return traits.MotionEdgeFacts(itemMotionNodes(items, m.GroupField != ""), m.SelectedIdx, motionConfig)
}
