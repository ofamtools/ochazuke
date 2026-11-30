package tree

// SetScrollOff sets the rows kept between the active row and the edge it
// approaches, and re-clamps the offset (traits.ViewportConfigurable).
func (m *Model) SetScrollOff(n int) {
	m.ScrollOff = max(0, n)
	m.Clamp()
}

// SetViewportHeight sets PageSize from h, the rows the tree node is drawn in
// (a tree has no chrome of its own). h <= 0 is ignored.
func (m *Model) SetViewportHeight(h int) {
	if h <= 0 {
		return
	}
	m.PageSize = h
	m.Clamp()
}
