package form

import (
	"strconv"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/traits"
	"ofam.dev/ochazuke/ui"
)

// Viewport: the form's nav rows (fields, repeatable items, "+ Add" rows,
// group headers and the Submit row) are a cursor-mode traits viewport. All
// ten viewport motions go through traits.ViewportStep (HandleMotion), which
// moves the active row and keeps Model.Offset, the first drawn nav row, with
// the ScrollOff margin; the object motions (`}`/`{`) go through
// traits.MotionStep (motion.go).
//
// Who draws the offset: until a scroll motion (motion.scroll.*, ctrl+e and
// ctrl+y) runs, the node carries no "offset" prop and the renderer follows the
// active row by itself (ui/draw_form.go, stateful or stateless), exactly as
// before the form kept an offset. A scroll motion holds the model's offset
// (OffsetHeld): View emits it as the "offset" prop, in nav rows, and the
// renderer starts the window at that row's first drawn line, keeping only the
// active control inside (the margin is the model's). The next motion of any
// other kind releases it; the renderer remembered the drawn window, so its
// own follow carries on from there with no jump. The same hold-until-cursor-
// motion rule as ui.NodeTarget.

// defaultPageSize is the page height used before a host sets PageSize.
const defaultPageSize = 10

// viewportFactKeys are the traits.ViewportFacts the form exposes; offset,
// cursor, total and height are left out because the renderer, not the form,
// draws the offset until a scroll motion holds it.
var viewportFactKeys = []string{"atTop", "atBottom", "atLeft", "atRight", "empty", "scrollable"}

// SetScrollOff sets the scroll margin kept around the active row.
func (m *Model) SetScrollOff(n int) { m.ScrollOff = max(0, n) }

// SetViewportHeight sets the page height (in nav rows) for page and scroll
// motions.
func (m *Model) SetViewportHeight(h int) {
	if h > 0 {
		m.PageSize = h
	}
}

// viewportState is the form's viewport, clamped: the offset keeps the active
// row inside the margin.
func (m *Model) viewportState() traits.ViewportState {
	h := m.PageSize
	if h <= 0 {
		h = defaultPageSize
	}
	st := traits.ViewportState{Cursor: m.ActiveIdx, Offset: m.Offset, Total: len(m.navRows()), Height: h}
	return traits.ViewportClamp(st, m.viewportConfig())
}

func (m *Model) viewportConfig() traits.ViewportConfig {
	return traits.ViewportConfig{ScrollOff: m.ScrollOff}
}

func isScrollMotion(id string) bool { return id == "motion.scroll.down" || id == "motion.scroll.up" }

// HandleMotion implements traits.Navigable: the ten viewport motions through
// traits.ViewportStep (a scroll motion moves the view one row per count, and
// the active row only when it would leave the margin, and holds the offset)
// and the object motions through traits.MotionStep (stepBlock). A motion that
// moves the active row stops editing. HandleCommand routes these commands
// here.
func (m *Model) HandleMotion(cmd core.Command) bool {
	if m.spillSection(cmd) {
		return true
	}
	next, _, handled := traits.ViewportStep(m.viewportState(), m.viewportConfig(), cmd)
	if !handled {
		return m.stepBlock(cmd)
	}
	scroll := isScrollMotion(cmd.ID)
	if !scroll || next.Cursor != m.ActiveIdx {
		m.move(next.Cursor)
	}
	m.Offset, m.OffsetHeld = next.Offset, scroll
	return true
}

// traitNames lists the traits the form's node declares: nav, scroll and
// motion always (a form without blocks answers `}`/`{` with its edge facts),
// filter when FilterSpec is set and fold when the form is grouped.
func (m *Model) traitNames() []string {
	out := []string{traits.TraitNav, traits.TraitScroll, traits.TraitMotion}
	if m.FilterSpec != nil {
		out = append(out, traits.TraitFilter)
	}
	if m.grouped() {
		out = append(out, traits.TraitFold)
	}
	return out
}

// viewTraits adds the viewport, block, group and fold facts and the
// scrollOff, offset and groups props to a View.
func (m *Model) viewTraits(props, facts map[string]any, groups []ui.FormGroup) {
	st := m.viewportState()
	vf := traits.ViewportFacts(st, m.viewportConfig())
	for _, k := range viewportFactKeys {
		facts[k] = vf[k]
	}
	for k, v := range m.blockFacts() {
		facts[k] = v
	}
	for k, v := range m.groupFacts() {
		facts[k] = v
	}
	if m.ScrollOff > 0 {
		props["scrollOff"] = m.ScrollOff
	}
	if m.OffsetHeld {
		props["offset"] = st.Offset
	}
	if groups != nil {
		props["groups"] = groups
		if labels := m.fieldLabels(m.outline(m.shownIndices())); labels != nil {
			props["labels"] = labels
		}
	}
}

// offsetKey is the held offset's part of the cache key ("" while the
// renderer follows on its own, so an unscrolled form keeps its key).
func (m *Model) offsetKey() string {
	if !m.OffsetHeld {
		return ""
	}
	return "\x00off:" + strconv.Itoa(m.viewportState().Offset)
}
