package picker

// Viewport configuration (traits.ViewportConfigurable). The picker and the
// renderer keep one scroll margin: View emits the picker's ScrollOff as the
// node's "scrollOff" prop, so when the renderer follows the cursor (offset 0
// and no known height) it pads by the same rows the picker's own clamp uses,
// and ctrl+e/ctrl+y never fight the follow. Once a host sets the viewport
// height, the picker's offset is exact and View always emits it.

// queryRows is the picker's own chrome: the query prompt row above the list.
const queryRows = 1

// SetScrollOff sets the rows kept between the cursor and the edge it
// approaches, and re-clamps the offset.
func (m *Model) SetScrollOff(n int) {
	m.ScrollOff = max(0, n)
	m.clamp()
}

// SetViewportHeight sets the list height from h, the rows the picker node is
// drawn in, minus the query row. h <= queryRows is ignored.
func (m *Model) SetViewportHeight(h int) {
	if h <= queryRows {
		return
	}
	m.ViewportHeight = h - queryRows
	m.clamp()
}

// viewportProps adds the offset and margin props: "offset" whenever the
// picker owns it (a known height) or it is non-zero, and "scrollOff" always.
func (m *Model) viewportProps(p map[string]any) {
	if m.Offset > 0 || m.ViewportHeight > 0 {
		p["offset"] = m.Offset
	}
	p["scrollOff"] = m.ScrollOff
}

// SetWrap sets whether motion.down/motion.up wrap at the ends
// (traits.WrapConfigurable).
func (m *Model) SetWrap(on bool) { m.Wrap = on }
