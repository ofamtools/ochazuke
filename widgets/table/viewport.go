package table

// headerRows is the table's own chrome: the column header and its rule.
const headerRows = 2

// SetScrollOff sets the rows kept between the selected row and the edge it
// approaches, and re-clamps the offset (traits.ViewportConfigurable).
func (m *Model) SetScrollOff(n int) {
	m.ScrollOff = max(0, n)
	m.clamp(len(m.Items()))
}

// SetViewportHeight sets PageSize from h, the rows the table node is drawn
// in, minus the header and its rule. h <= headerRows+1 is ignored, so a table
// too short to show a row keeps its page size.
func (m *Model) SetViewportHeight(h int) {
	if h <= headerRows+1 {
		return
	}
	m.PageSize = h - headerRows
	m.clamp(len(m.Items()))
}
