package bindings

import "ofam.dev/ochazuke/core"

// HandleMotion implements traits.Navigable through the bindings table's own
// HandleMotion (widgets/table). HandleCommand reaches the same method through
// the table's HandleCommand.
func (m *Model) HandleMotion(cmd core.Command) bool {
	return m.list.HandleMotion(cmd)
}
