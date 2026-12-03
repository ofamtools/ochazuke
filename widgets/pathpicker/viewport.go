package pathpicker

// SetScrollOff sets the scroll margin of the entry list
// (traits.ViewportConfigurable).
func (m *Model) SetScrollOff(n int) { m.list.SetScrollOff(n) }

// SetViewportHeight passes h, the rows the path picker's children are drawn
// in, to the entry list, less the error line while one shows.
func (m *Model) SetViewportHeight(h int) {
	if m.Err != "" {
		h--
	}
	m.list.SetViewportHeight(h)
}
