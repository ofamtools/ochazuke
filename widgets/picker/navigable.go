package picker

import (
	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/traits"
)

var _ traits.Navigable = (*Model)(nil)

// HandleMotion implements traits.Navigable: the ten viewport motions of
// trait.nav and trait.scroll through traits.ViewportStep. HandleCommand
// routes these commands here.
func (m *Model) HandleMotion(cmd core.Command) bool {
	next, _, ok := traits.ViewportStep(m.viewportState(m.rows()), m.viewportConfig(), cmd)
	if ok {
		m.SelectedIdx, m.Offset = next.Cursor, next.Offset
	}
	return ok
}
