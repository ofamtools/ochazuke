package diff

import (
	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/traits"
)

var _ traits.Navigable = (*Model)(nil)

// HandleMotion implements traits.Navigable: the ten viewport motions move
// the row cursor through traits.ViewportStep and the object motions (`}`/`{`
// between hunks, motion.object.* over hunks and files) go through
// traits.MotionStep. HandleCommand routes these commands here.
func (m *Model) HandleMotion(cmd core.Command) bool {
	rows := m.Rows()
	m.clamp(len(rows))
	if next, _, handled := traits.ViewportStep(m.viewportState(len(rows)), m.viewportConfig(), cmd); handled {
		m.Cursor, m.Offset = next.Cursor, next.Offset
		return true
	}
	return m.stepMotion(rows, cmd)
}
