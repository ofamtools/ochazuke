package modal

// Viewport configuration of modals. Every adapter whose body is a scrolling
// widget forwards SetScrollOff (and SetViewportHeight, the rows of the node
// with the modal's FocusID) to that widget, so traits.ViewportConfigurable
// reaches through the modal. Stack.SetScrollOff applies one margin to every
// modal that takes one, now and on every later Push; it checks for the
// method, never for a modal type or ID.

// scrollOffSetter is the part of traits.ViewportConfigurable the stack
// applies.
type scrollOffSetter interface{ SetScrollOff(n int) }

// SetScrollOff stores n as the scroll margin of every modal on the stack and
// of every modal pushed later that takes one.
func (st *Stack) SetScrollOff(n int) {
	if st == nil {
		return
	}
	st.scrollOff, st.hasScrollOff = max(0, n), true
	for _, m := range st.modals {
		applyScrollOff(m, st.scrollOff)
	}
}

// ScrollOff returns the margin set by SetScrollOff and whether one was set.
func (st *Stack) ScrollOff() (int, bool) {
	if st == nil {
		return 0, false
	}
	return st.scrollOff, st.hasScrollOff
}

func (st *Stack) applyStoredScrollOff(m Modal) {
	if st.hasScrollOff {
		applyScrollOff(m, st.scrollOff)
	}
}

func applyScrollOff(m Modal, n int) {
	if s, ok := m.(scrollOffSetter); ok {
		s.SetScrollOff(n)
	}
}

// SetScrollOff forwards the scroll margin to the picker.
func (m *PickerModal) SetScrollOff(n int) { m.pm.SetScrollOff(n) }

// SetViewportHeight forwards the picker node's drawn height to the picker.
func (m *PickerModal) SetViewportHeight(h int) { m.pm.SetViewportHeight(h) }

// SetScrollOff forwards the scroll margin to the palette.
func (m *PaletteModal) SetScrollOff(n int) { m.pal.SetScrollOff(n) }

// SetViewportHeight forwards the palette's drawn height to the palette.
func (m *PaletteModal) SetViewportHeight(h int) { m.pal.SetViewportHeight(h) }

// SetScrollOff forwards the scroll margin to the path picker.
func (m *PathPickerModal) SetScrollOff(n int) {
	if m.pp != nil {
		m.pp.SetScrollOff(n)
	}
}

// SetViewportHeight forwards the path picker body's drawn height.
func (m *PathPickerModal) SetViewportHeight(h int) {
	if m.pp != nil {
		m.pp.SetViewportHeight(h)
	}
}

// SetScrollOff forwards the scroll margin to the reader.
func (m *MarkdownModal) SetScrollOff(n int) { m.md.SetScrollOff(n) }

// SetViewportHeight forwards the reader's drawn height. From then on View
// keeps the reader's PageSize instead of estimating it from the screen.
func (m *MarkdownModal) SetViewportHeight(h int) {
	if h > 0 {
		m.md.SetViewportHeight(h)
		m.sized = true
	}
}
