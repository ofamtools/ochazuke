package ui

import (
	"strings"

	"ofam.dev/ochazuke/buffer"
	"ofam.dev/ochazuke/layout"
)

// focusGutterW is the width a borderless focusable stack keeps free on its
// left for the focus mark: one cell for the glyph and one space. The gutter
// is always there, so the row's content never moves when the focus does.
const focusGutterW = 2

// parkedCursorGlyph marks the selected row of a container without the focus.
const parkedCursorGlyph = "▸"

// hasFocusGutter reports whether n is a borderless focusable stack: the
// renderer draws its focus and cursor state as a gutter mark and a row tint.
// The prop focusGutter:false opts a node out.
func hasFocusGutter(n *ViewNode) bool {
	return n.Focusable && !n.Border && (n.Kind == KindHStack || n.Kind == KindVStack) && n.propBoolDefault("focusGutter", true)
}

func factBool(n *ViewNode, name string) bool { return n.Facts[name] == true }

// focusedBadgeStyle is the style of a badge run inside focused text: the
// focus chip, so it follows the theme's focus role, on the row's background.
func (c *ctx) focusedBadgeStyle(base ToneStyle) ToneStyle {
	ts := focusChromeTone(c.st, "focus.title", true)
	if ts == (ToneStyle{}) {
		return base
	}
	ts.Bold = true
	return ts
}

// drawFocusRow paints a borderless focusable stack in one of four states:
// the focus target (focus bar, "selected" tint), the selected row of an
// unfocused container (dim marker, "selected.inactive" tint), the parent of
// the focus target (the child draws its own focus; labels brighten), or none.
func (c *ctx) drawFocusRow(rn *rnode, lr layout.Rect) {
	switch {
	case rn.isFocus:
		tint := c.focusedTextStyle()
		c.drawTintedRow(rn, lr, tint, focusGutterGlyph, c.st.tone("focus.indicator"), labelLift(tint))
	case rn.onFocus:
		sub := *c
		sub.st = c.st.withLift(labelLift(c.st.tone("focus.fg")))
		sub.drawKids(rn)
		c.overlays, c.merges, c.items = sub.overlays, sub.merges, sub.items
	case factBool(rn.n, "selected") && c.st.tone("selected.inactive") != (ToneStyle{}):
		c.drawTintedRow(rn, lr, c.st.tone("selected.inactive"), parkedCursorGlyph, c.st.tone("muted"), nil)
	default:
		c.drawKids(rn)
	}
}

// labelLift redraws plain and muted text in ts, so a row's label reads in the
// row's state while text with a tone of its own keeps it.
func labelLift(ts ToneStyle) map[string]ToneStyle {
	if ts.Fg == "" {
		return nil
	}
	ts.Bg = ""
	return map[string]ToneStyle{"text": ts, "muted": ts}
}

func (s *styler) withLift(lift map[string]ToneStyle) *styler {
	if s == nil || lift == nil {
		return s
	}
	out := *s
	out.lift = lift
	return &out
}

// drawTintedRow draws rn's children over the tint and puts the mark in the
// first gutter cell of every line.
func (c *ctx) drawTintedRow(rn *rnode, lr layout.Rect, tint ToneStyle, glyph string, mark ToneStyle, lift map[string]ToneStyle) {
	sub := &ctx{r: c.r, st: c.st.withLift(lift), b: c.b, solved: c.solved, buf: buffer.New(lr.W, lr.H), ox: c.ox + lr.X, oy: c.oy + lr.Y}
	sub.drawKids(rn)
	c.overlays = append(c.overlays, sub.overlays...)
	c.merges = append(c.merges, sub.merges...)
	c.mergeItems(sub.items, 0, 0, nil)
	var cur *buffer.Cursor
	if sub.buf.Cursor.Shape != buffer.CursorHidden {
		cur = &sub.buf.Cursor
	}
	canvas := ToneStyle{Fg: tint.Fg, Bg: tint.Bg, Bold: tint.Bold}
	c.blitLines(lr, strings.Split(paintCanvas(sub.buf.String(), c.st.sgr(canvas)), "\n"), cur)
	mark.Bg = tint.Bg
	col := make([]string, lr.H)
	for y := range col {
		col[y] = c.st.paint(glyph, mark)
	}
	c.blitLines(layout.Rect{X: lr.X, Y: lr.Y, W: 1, H: lr.H}, col, nil)
}

// parkedText reports whether a focusable text is the selected one of a
// container without the focus.
func (c *ctx) parkedText(n *ViewNode) bool {
	return n.Focusable && factBool(n, "selected") && c.st.tone("selected.inactive") != (ToneStyle{})
}

// textParts is a text node's display text, spans and badge span indexes.
// The focusedText prop replaces all three while the node holds the focus.
func textParts(n *ViewNode, focused bool) (string, []ToneSpan, []int) {
	if focused {
		if ft := n.propString("focusedText"); ft != "" {
			return ft, nil, nil
		}
	}
	return resolveTextNodeBadges(n)
}

func (c *ctx) textBase(n *ViewNode, focused, parked bool) ToneStyle {
	base := c.st.tone(toneOr(n.Tone, "text"))
	switch {
	case focused:
		return c.focusedTextStyle()
	case parked:
		return mergeTone(base, c.st.tone("selected.inactive"))
	}
	return base
}

// textSpans resolves spans over base. Focused text carries the row's
// background and weight through every span and draws its badges as focus
// chips; parked text inverts its badges, so all three states differ.
func (c *ctx) textSpans(spans []ToneSpan, badges []int, base ToneStyle, focused, parked bool) []rspan {
	rsp := c.st.resolveSpans(spans, base)
	for _, i := range badges {
		switch {
		case focused:
			rsp[i].ts = c.focusedBadgeStyle(base)
		case parked:
			rsp[i].ts.Reverse = !rsp[i].ts.Reverse
		}
	}
	if !focused || base.Bg == "" {
		return rsp
	}
	for i := range rsp {
		if rsp[i].ts.Bg == "" {
			rsp[i].ts.Bg = base.Bg
		}
		rsp[i].ts.Bold = rsp[i].ts.Bold || base.Bold
	}
	return rsp
}
