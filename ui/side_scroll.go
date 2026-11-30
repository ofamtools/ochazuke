package ui

import "ofam.dev/ochazuke/traits"

// Side scroll: the horizontal margin of single-line text (KindInput without
// "multiline", and the text fields of KindForm), the left and right
// counterpart of Renderer.ScrollOff, like Vim's 'sidescrolloff'.
//
// With a margin of 0 (Renderer.SideScrollOff, else the node prop
// "sideScrollOff") the drawn text starts at the least scroll that keeps the
// cursor in view, recomputed every frame: the original behaviour, unchanged.
// With a margin above 0 the renderer remembers the column offset of each
// node under sideMemoID(id) and moves it with traits.ScrollRevealX only when
// the cursor comes within the margin of an edge. A synthetic ID or stateless
// follow (Renderer.StatelessScrollFollow, the "followStateless" prop) keeps
// the margin but no memory: each frame starts from column 0.

// sideMemoID is the scroll memo ID of id's horizontal text offset.
func sideMemoID(id string) string { return id + "#x" }

func (c *ctx) sidePad(n *ViewNode) int {
	if v, ok := n.propInt("sideScrollOff"); ok {
		return v
	}
	return c.r.SideScrollOff
}

// lineStart returns the first rune to draw of the single-line text rs, with
// the cursor at rune ci, in a view of view columns (the cursor takes a
// column, so it may sit after the last rune). key scopes the remembered
// offset, so a new key (another form field) starts from column 0. marker is
// the columns a cut-off marker takes at the right edge (a form field's "…"),
// which the margin does not count as text.
func (c *ctx) lineStart(rn *rnode, key string, rs []rune, ci, view, marker int) int {
	pad := c.sidePad(rn.n)
	if pad <= 0 {
		start := 0
		for start < ci && runesW(rs[start:ci]) > max(0, view-1) {
			start++
		}
		return start
	}
	id := sideMemoID(rn.id)
	memo := !c.followStateless(rn)
	off := 0
	if memo {
		off, _ = c.r.recallScroll(id, key)
	}
	cw := 1
	if ci < len(rs) {
		cw = max(1, runeW(rs[ci]))
	}
	st := traits.ScrollState{OffsetX: off, ContentW: runesW(rs) + 1, ViewW: max(1, view-marker)}
	off = traits.ScrollRevealX(st, traits.ScrollConfig{SideScrollOff: pad}, traits.ItemSpan{X: runesW(rs[:ci]), W: cw}).OffsetX
	if memo {
		c.r.rememberScroll(id, key, off)
	}
	return runeAtCol(rs, off)
}

// runeAtCol returns the index of the first rune of rs that starts at or after
// display column col (a wide rune cut by col is skipped).
func runeAtCol(rs []rune, col int) int {
	x := 0
	for i, r := range rs {
		if x >= col {
			return i
		}
		x += runeW(r)
	}
	return len(rs)
}
