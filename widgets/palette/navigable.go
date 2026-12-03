package palette

import "ofam.dev/ochazuke/core"

// HandleMotion implements traits.Navigable: a motion goes to the focused
// part, the argument form's HandleMotion while the form has the focus, else
// the command list's (widgets/picker). HandleCommand reaches the same
// methods through the form's and the picker's HandleCommand.
func (m *Model) HandleMotion(cmd core.Command) bool {
	m.Sync()
	if m.FocusForm && m.ActiveForm != nil {
		return m.ActiveForm.HandleMotion(cmd)
	}
	if m.Picker == nil {
		return false
	}
	handled := m.Picker.HandleMotion(cmd)
	if handled {
		m.Sync()
	}
	return handled
}
