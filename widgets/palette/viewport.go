package palette

// SetScrollOff sets the scroll margin of the command list and of every
// argument form, including forms built later (traits.ViewportConfigurable).
// The command list's ScrollOff is the palette's margin.
func (m *Model) SetScrollOff(n int) {
	if m.Picker != nil {
		m.Picker.SetScrollOff(n)
	}
	for _, f := range m.forms {
		f.SetScrollOff(n)
	}
}

// SetViewportHeight passes h, the rows the palette is drawn in, to the
// command list, which fills the palette's height (beside the arguments panel
// when there is one).
func (m *Model) SetViewportHeight(h int) {
	if m.Picker != nil {
		m.Picker.SetViewportHeight(h)
	}
}

// SetWrap makes the command list's up/down motions wrap at the ends
// (traits.WrapConfigurable).
func (m *Model) SetWrap(on bool) {
	if m.Picker != nil {
		m.Picker.SetWrap(on)
	}
}
