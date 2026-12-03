package bindings

// filterRows is the editor's chrome above its table: the one-line filter
// input.
const filterRows = 1

// SetScrollOff sets the scroll margin of the declarations table
// (traits.ViewportConfigurable).
func (m *Model) SetScrollOff(n int) { m.list.SetScrollOff(n) }

// SetViewportHeight passes h, the rows the editor is drawn in, minus the
// filter row (and the error line while one shows) to the declarations table,
// which subtracts its own header.
func (m *Model) SetViewportHeight(h int) {
	h -= filterRows
	if m.filterErr != "" {
		h--
	}
	m.list.SetViewportHeight(h)
}
