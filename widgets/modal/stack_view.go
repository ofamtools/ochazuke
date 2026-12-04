package modal

import (
	"maps"

	"ofam.dev/ochazuke/ui"
)

// How Stack.Views draws the modals under the top one (the setting an app
// maps to it, for example "modal.stackUnder").
const (
	// StackUnderOverlap draws every modal at its own size, the top one
	// over the rest (what an app that draws each modal's View gets).
	StackUnderOverlap = "overlap"
	// StackUnderHidden draws only the top modal.
	StackUnderHidden = "hidden"
	// StackUnderVisible draws every modal, each one under the top a step
	// larger than the one above it and framed with the unfocused border
	// (theme token unfocused.border), so the levels nest outward around
	// the focused top and the focus border moves outward as esc closes
	// them.
	StackUnderVisible = "visible"
)

// stackUnderStep is how many percent each level under the top grows.
const stackUnderStep = 4

// Views returns the overlay node of every modal, bottom to top, drawn as
// under says ("" = StackUnderOverlap). The top modal is always last and
// unchanged.
func (st *Stack) Views(w, h int, under string) []ui.ViewNode {
	if st == nil || len(st.modals) == 0 {
		return nil
	}
	last := len(st.modals) - 1
	top := st.View(st.modals[last], w, h)
	if under == StackUnderHidden {
		return []ui.ViewNode{top}
	}
	out := make([]ui.ViewNode, 0, len(st.modals))
	for i, m := range st.modals[:last] {
		v := st.View(m, w, h)
		if under == StackUnderVisible {
			v = underLevel(v, top, (last-i)*stackUnderStep)
		}
		out = append(out, v)
	}
	return append(out, top)
}

// underLevel frames v with the unfocused border and makes it grow
// percent points wider (and taller, when the top sets a height) than top.
func underLevel(v, top ui.ViewNode, grow int) ui.ViewNode {
	props := maps.Clone(v.Props)
	if props == nil {
		props = map[string]any{}
	}
	props["borderToken"] = "unfocused.border"
	growPct(props, top.Props, "widthPct", grow)
	growPct(props, top.Props, "heightPct", grow)
	v.Props = props
	v.Tone = ""
	return v
}

// growPct sets props[key] to at least topProps[key]+grow (capped at 100)
// when the top sets key.
func growPct(props, topProps map[string]any, key string, grow int) {
	t, ok := topProps[key].(int)
	if !ok {
		return
	}
	own, _ := props[key].(int)
	props[key] = min(100, max(own, t+grow))
}
