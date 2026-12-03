package markdown

import (
	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/traits"
)

var _ traits.Navigable = (*Model)(nil)

// HandleMotion implements traits.Navigable: the ten viewport motions move
// the reading offset through traits.ViewportStep (offset mode) and the
// object motions (`}`/`{` to the next or previous heading, motion.object.*,
// motion.same.*) go through traits.MotionStep. HandleCommand routes these
// commands here.
func (m *Model) HandleMotion(cmd core.Command) bool {
	m.clamp()
	if next, _, handled := traits.ViewportStep(m.viewportState(), m.viewportConfig(), cmd); handled {
		m.Offset = next.Offset
		m.syncHeading()
		return true
	}
	return m.stepMotion(cmd)
}
