package ui

import (
	"strings"

	"ofam.dev/ochazuke/buffer"
	"ofam.dev/ochazuke/layout"
)

// Optional panel tones. A theme that defines none of them draws panels as
// before; each one a theme defines takes effect by itself.
const (
	tonePanelFocusBorder = "panel.focus.border"
	tonePanelFocusTitle  = "panel.focus.title"
	tonePanelFocusBg     = "panel.focus.bg"
	tonePanelUnfocused   = "panel.unfocused"
)

// isInnermostFocusPanel reports whether rn holds the focus and no panel
// below it does: of nested panels only the one closest to the focus is it.
func isInnermostFocusPanel(rn *rnode) bool {
	return rn.onFocus && !holdsFocusPanel(rn.kids)
}

func holdsFocusPanel(kids []*rnode) bool {
	for _, k := range kids {
		if k.onFocus && (k.n.Kind == KindPanel || holdsFocusPanel(k.kids)) {
			return true
		}
	}
	return false
}

// panelBorderStyle is borderStyle, except that the innermost focused panel
// of a theme with panel.focus.border draws that tone as declared (the focus
// colour is not swapped for the accent). A node's own Tone or unread state
// and its borderToken still win.
func (c *ctx) panelBorderStyle(rn *rnode, innermost bool) ToneStyle {
	if innermost && rn.n.Tone == "" && !rn.n.Unread {
		if ts := c.st.th.Tone(tonePanelFocusBorder); ts != (ToneStyle{}) {
			return c.semanticBorder(rn, ts)
		}
	}
	return c.borderStyle(rn)
}

// panelTitleStyle is titleStyle, except that the innermost focused panel of
// a theme with panel.focus.title draws that tone; a node's Tone still sets
// the title's colour.
func (c *ctx) panelTitleStyle(rn *rnode, innermost bool) ToneStyle {
	if !innermost {
		return c.titleStyle(rn)
	}
	ts := c.st.th.Tone(tonePanelFocusTitle)
	if ts == (ToneStyle{}) {
		return c.titleStyle(rn)
	}
	if rn.n.Tone != "" {
		if fg := c.st.tone(rn.n.Tone).Fg; fg != "" {
			ts.Fg = fg
		}
	}
	return ts
}

// drawPanelKids draws a panel's children: over panel.focus.bg in the
// innermost focused panel, under panel.unfocused in a panel without the
// focus, and plainly when the theme defines neither.
func (c *ctx) drawPanelKids(rn *rnode, lr layout.Rect, innermost bool) {
	if innermost && lr.W > 2 && lr.H > 2 {
		if bg := c.st.th.Tone(tonePanelFocusBg).Bg; bg != "" {
			c.drawFilledKids(rn, layout.Rect{X: lr.X + 1, Y: lr.Y + 1, W: lr.W - 2, H: lr.H - 2}, bg)
			return
		}
	}
	if !rn.onFocus {
		if dim := c.st.th.Tone(tonePanelUnfocused); dim != (ToneStyle{}) {
			c.drawOverlaidKids(rn, dim)
			return
		}
	}
	c.drawKids(rn)
}

// drawFilledKids draws rn's children and lays bg under every cell of ir
// that has no background of its own, so selected rows keep theirs.
func (c *ctx) drawFilledKids(rn *rnode, ir layout.Rect, bg string) {
	sub := &ctx{r: c.r, st: c.st, b: c.b, solved: c.solved, buf: buffer.New(ir.W, ir.H), ox: c.ox + ir.X, oy: c.oy + ir.Y}
	sub.drawKids(rn)
	c.overlays = append(c.overlays, sub.overlays...)
	c.merges = append(c.merges, sub.merges...)
	c.mergeItems(sub.items, 0, 0, nil)
	var cur *buffer.Cursor
	if sub.buf.Cursor.Shape != buffer.CursorHidden {
		cur = &sub.buf.Cursor
	}
	filled := paintCanvas(sub.buf.String(), c.st.sgr(ToneStyle{Bg: bg}))
	c.blitLines(ir, strings.Split(filled, "\n"), cur)
}

// drawOverlaidKids draws rn's children with over merged into every tone.
// Nothing drawn under an overlay is cached (cacheable), so it never leaks
// into a later frame that draws the same subtree without it.
func (c *ctx) drawOverlaidKids(rn *rnode, over ToneStyle) {
	sub, st := *c, *c.st
	st.rowOverlay = mergeTone(st.rowOverlay, over)
	sub.st = &st
	sub.drawKids(rn)
	c.overlays, c.merges, c.items = sub.overlays, sub.merges, sub.items
}
