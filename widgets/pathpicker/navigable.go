package pathpicker

import "ofam.dev/ochazuke/core"

// HandleMotion implements traits.Navigable through the entry list's
// HandleMotion (widgets/picker). HandleCommand reaches the same method
// through the list's HandleCommand; motion.left and motion.right stay
// HandleCommand's (parent directory, open).
func (m *Model) HandleMotion(cmd core.Command) bool {
	return m.list.HandleMotion(cmd)
}
