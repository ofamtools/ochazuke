package diff

// borderRows is the viewer's own chrome: the panel's top and bottom border.
const borderRows = 2

// SetScrollOff sets the rows kept between the cursor and the edge it
// approaches, and re-clamps the offset (traits.ViewportConfigurable).
func (m *Model) SetScrollOff(n int) {
	m.ScrollOff = max(0, n)
	m.clamp(len(m.Rows()))
}

// SetViewportHeight sets PageSize from h, the rows the viewer node is drawn
// in, minus the panel border. h <= borderRows is ignored.
func (m *Model) SetViewportHeight(h int) {
	if h <= borderRows {
		return
	}
	m.PageSize = h - borderRows
	m.clamp(len(m.Rows()))
}
