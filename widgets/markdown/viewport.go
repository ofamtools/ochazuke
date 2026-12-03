package markdown

// borderRows is the reader's own chrome: the content panel's top and bottom
// border.
const borderRows = 2

// SetScrollOff sets the lines kept between a revealed heading or link and the
// edge it approaches (traits.ViewportConfigurable).
func (m *Model) SetScrollOff(n int) {
	m.ScrollOff = max(0, n)
	m.clamp()
}

// SetViewportHeight sets PageSize from h, the rows the reader node is drawn
// in, minus the content panel's border. h <= borderRows is ignored.
func (m *Model) SetViewportHeight(h int) {
	if h <= borderRows {
		return
	}
	m.PageSize = h - borderRows
	m.clamp()
}
