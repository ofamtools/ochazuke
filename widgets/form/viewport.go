package form

import (
	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/traits"
	"ofam.dev/ochazuke/ui"
)

// Viewport: the form's nav rows (fields, repeatable items, "+ Add" rows,
// group headers and the Submit row) are a cursor-mode traits viewport.
// motion.down/up/top/bottom, motion.half.* and motion.page.* step the active
// row through traits.ViewportStep (HandleMotion); the renderer owns the drawn
// offset (ui/draw_form.go), so motion.scroll.* stays unhandled. View merges the viewport facts and
// declares the nav and scroll traits (plus filter when FilterSpec is set and
// fold when the form is grouped).

// defaultPageSize is the page height used before a host sets PageSize.
const defaultPageSize = 10

// viewportFactKeys are the traits.ViewportFacts the form exposes; offset,
// cursor, total and height are left out because the form keeps no offset.
var viewportFactKeys = []string{"atTop", "atBottom", "atLeft", "atRight", "empty", "scrollable"}

// SetScrollOff sets the scroll margin kept around the active row.
func (m *Model) SetScrollOff(n int) { m.ScrollOff = max(0, n) }

// SetViewportHeight sets the page height (in nav rows) for page motions.
func (m *Model) SetViewportHeight(h int) {
	if h > 0 {
		m.PageSize = h
	}
}

func (m *Model) viewportState() traits.ViewportState {
	h := m.PageSize
	if h <= 0 {
		h = defaultPageSize
	}
	return traits.ViewportState{Cursor: m.ActiveIdx, Total: len(m.navRows()), Height: h}
}

func (m *Model) viewportConfig() traits.ViewportConfig {
	return traits.ViewportConfig{ScrollOff: m.ScrollOff}
}

// HandleMotion implements traits.Navigable: it moves the active row one
// row, to the top or bottom, half or a whole page, through
// traits.ViewportStep, and stops editing. motion.scroll.* are not handled yet
// (the form keeps no drawn offset). HandleCommand routes these commands here.
func (m *Model) HandleMotion(cmd core.Command) bool {
	switch cmd.ID {
	case "motion.down", "motion.up", "motion.top", "motion.bottom",
		"motion.half.down", "motion.half.up", "motion.page.down", "motion.page.up":
	default:
		return false
	}
	next, _, _ := traits.ViewportStep(m.viewportState(), m.viewportConfig(), cmd)
	m.move(next.Cursor)
	return true
}

// traitNames lists the traits the form's node declares.
func (m *Model) traitNames() []string {
	out := []string{traits.TraitNav, traits.TraitScroll}
	if m.FilterSpec != nil {
		out = append(out, traits.TraitFilter)
	}
	if m.grouped() {
		out = append(out, traits.TraitFold)
	}
	return out
}

// viewTraits adds the viewport, group and fold facts and the scrollOff and
// groups props to a View.
func (m *Model) viewTraits(props, facts map[string]any, groups []ui.FormGroup) {
	vf := traits.ViewportFacts(m.viewportState(), m.viewportConfig())
	for _, k := range viewportFactKeys {
		facts[k] = vf[k]
	}
	for k, v := range m.groupFacts() {
		facts[k] = v
	}
	if m.ScrollOff > 0 {
		props["scrollOff"] = m.ScrollOff
	}
	if groups != nil {
		props["groups"] = groups
		if labels := m.fieldLabels(m.outline(m.shownIndices())); labels != nil {
			props["labels"] = labels
		}
	}
}
