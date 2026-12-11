package ui

import (
	"ofam.dev/ochazuke/layout"
	"ofam.dev/ochazuke/traits"
)

// Scroll follow: how KindScroll containers and scrollable leaf nodes
// (wrapped/multi-line KindTree, and KindTree/KindTable without an explicit
// "offset" prop) pick their drawn offset.
//
// The Renderer remembers the last drawn offset of each scroll viewport with
// a real (non-synthetic) ID. That memory is render-local view state, the same
// category as the subtree buffer cache; it never reads an app store. On each
// frame a KindScroll container picks its offset in this order:
//
//  1. Stateless follow (Renderer.StatelessScrollFollow, the node prop
//     "followStateless", or a container without a real ID): the original
//     computation: "followTail", the "offset" prop, "scrollToHighlight",
//     then the focused descendant pinned flush to the bottom edge from 0.
//  2. "followTail": the content end.
//  3. An explicit "offset" prop.
//  4. "scrollToHighlight": the first highlighted line in the first Markdown
//     child with a highlight term, with "highlightContextLines" above it.
//  5. A focused descendant in the container (directly, or the visible part of
//     it inside a nested scroll container): traits.ScrollReveal from the
//     anchored offset with the scroll-off padding, so the view moves only
//     when the focused unit leaves the padded window.
//  6. Otherwise the current item: the last descendant in drawing order whose
//     anchor fact (the "anchorFact" prop, default DefaultScrollAnchorFact)
//     is true, revealed the same way. A list that marks what another panel
//     shows keeps that row in view while the focus is elsewhere.
//  7. Otherwise the anchored offset.
//
// The anchored offset is identity based, not index based: each frame
// remembers an anchor item (the focus target, else the current item, else
// the first item drawn at the window top) and the row it was drawn on. The
// next frame finds that item by ID and puts it back on the same screen row
// (traits.ScrollAnchor), so rows inserted or removed above it never push the
// item out of the window. When the anchor is gone, the remembered offset is
// used. The "scrollAnchor" prop set to false keeps the plain remembered
// offset.
//
// Wrapped/multi-line KindTree nodes use the same remembered visual-line offset,
// scroll-off padding, scrollKey reset, and followStateless opt-out via
// revealScroll (seeding from props.offset only before a memo exists, because
// tree.Model's offset is in logical rows rather than wrapped screen lines).
//
// The result is clamped to [0, maxOff] and remembered. A "scrollKey" prop that
// differs from the remembered one drops the remembered offset first.

// maxScrollMemos bounds the remembered offsets; the least recently drawn
// containers are forgotten first.
const maxScrollMemos = 256

// DefaultScrollAnchorFact is the boolean fact that marks a scroll
// container's current item when the container's "anchorFact" prop is unset.
const DefaultScrollAnchorFact = "active"

type scrollMemo struct {
	offset int
	key    string
	frame  uint64

	// anchorID is the item the offset is anchored to and anchorRel the row,
	// relative to the window top, it was drawn on ("" = no anchor).
	anchorID  string
	anchorRel int
}

// peekScroll returns the remembered offset of id for content key without
// mutating scrollMemos.
func (r *Renderer) peekScroll(id, key string) (int, bool) {
	m, ok := r.scrollMemos[id]
	if !ok || m.key != key {
		return 0, false
	}
	return m.offset, true
}

// touchScroll refreshes id's LRU frame timestamp on a subtree cache hit.
func (r *Renderer) touchScroll(id string) {
	if m, ok := r.scrollMemos[id]; ok {
		m.frame = r.frame
		r.scrollMemos[id] = m
	}
}

// recallScroll returns the remembered offset of id for content key, dropping
// it when the key changed.
func (r *Renderer) recallScroll(id, key string) (int, bool) {
	m, ok := r.recallMemo(id, key)
	return m.offset, ok
}

// recallMemo returns the remembered memo of id for content key, dropping it
// when the key changed.
func (r *Renderer) recallMemo(id, key string) (scrollMemo, bool) {
	m, ok := r.scrollMemos[id]
	if !ok {
		return scrollMemo{}, false
	}
	if m.key != key {
		delete(r.scrollMemos, id)
		return scrollMemo{}, false
	}
	return m, true
}

func (r *Renderer) rememberScroll(id, key string, offset int) {
	r.rememberMemo(id, scrollMemo{offset: offset, key: key})
}

func (r *Renderer) rememberMemo(id string, m scrollMemo) {
	if r.scrollMemos == nil {
		r.scrollMemos = map[string]scrollMemo{}
	}
	m.frame = r.frame
	r.scrollMemos[id] = m
	if len(r.scrollMemos) <= maxScrollMemos {
		return
	}
	oldID, oldFrame := "", r.frame
	for k, m := range r.scrollMemos {
		if m.frame < oldFrame || oldID == "" {
			oldID, oldFrame = k, m.frame
		}
	}
	delete(r.scrollMemos, oldID)
}

// ScrollMemoLen reports how many scroll container offsets are remembered.
func (r *Renderer) ScrollMemoLen() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.scrollMemos)
}

// scrollPlan is one scroll container's laid-out content and chosen offset.
// Plans are computed once per frame (memoized on the builder by tree path)
// so an outer container can look at a nested container's offset before the
// nested one is drawn.
type scrollPlan struct {
	vw, vh, total, maxOff int
	bar                   bool
	crn                   *rnode
	sub                   layout.Solved
	offset                int
}

// planScroll lays out rn's content for the inner rect ir and picks its
// offset. It returns nil when the viewport is empty.
func (c *ctx) planScroll(rn *rnode, ir layout.Rect) *scrollPlan {
	if p, ok := c.b.plans[rn.path]; ok {
		return p
	}
	n := rn.n
	vw, vh := ir.W, ir.H
	if vw <= 0 || vh <= 0 {
		return nil
	}
	total := flowHeight(n.Children, vw, n.Gap, c.b.dens)
	bar := total > vh
	if bar {
		vw = max(1, vw-1)
		total = flowHeight(n.Children, vw, n.Gap, c.b.dens)
	}
	total = max(total, 1)

	cid := rn.path + "#content"
	box := layout.Box{ID: cid, Kind: layout.BoxStack, Gap: max(0, n.Gap)}
	crn := &rnode{n: &ViewNode{Kind: KindVStack}, id: cid, path: rn.path, onFocus: rn.onFocus}
	c.b.flow(&box, crn, n.Children, layout.Vertical, vw, total, true)
	p := &scrollPlan{vw: vw, vh: vh, total: total, maxOff: max(0, total-vh), bar: bar, crn: crn, sub: layout.Solve(box, vw, total)}
	if c.b.plans == nil {
		c.b.plans = map[string]*scrollPlan{}
	}
	c.b.plans[rn.path] = p
	p.offset = c.scrollOffset(rn, p)
	return p
}

func (c *ctx) followStateless(rn *rnode) bool {
	return rn.n.propBoolDefault("followStateless", c.r.StatelessScrollFollow) || IsSyntheticID(rn.id)
}

func (c *ctx) scrollPad(n *ViewNode) int {
	if v, ok := n.propInt("scrollOff"); ok {
		return v
	}
	return c.r.ScrollOff
}

// revealScroll advances rn's remembered vertical offset to keep span inside
// the padded viewport [offset+pad, offset+vh-pad], seeding from seed only
// before a memo exists for rn's current scrollKey.
func (c *ctx) revealScroll(rn *rnode, total, vh, seed int, span traits.ItemSpan, hasSpan bool) int {
	maxOff := max(0, total-vh)
	key := rn.n.propString("scrollKey")
	offset, remembered := c.r.recallScroll(rn.id, key)
	if !remembered {
		offset = seed
	}
	offset = min(max(offset, 0), maxOff)
	if hasSpan {
		st := traits.ScrollState{OffsetY: offset, ContentH: total, ViewH: vh}
		offset = traits.ScrollReveal(st, traits.ScrollConfig{ScrollOff: c.scrollPad(rn.n)}, span).OffsetY
	}
	offset = min(max(offset, 0), maxOff)
	c.r.rememberScroll(rn.id, key, offset)
	return offset
}

func (c *ctx) scrollOffset(rn *rnode, p *scrollPlan) int {
	if c.followStateless(rn) {
		return c.statelessOffset(rn, p)
	}
	n := rn.n
	key := n.propString("scrollKey")
	anchored := n.propBoolDefault("scrollAnchor", true)
	memo, _ := c.r.recallMemo(rn.id, key)
	st := traits.ScrollState{OffsetY: memo.offset, ContentH: p.total, ViewH: p.vh}
	cfg := traits.ScrollConfig{ScrollOff: c.scrollPad(n)}
	if anchored {
		st = anchoredState(st, cfg, p, memo)
	}
	st.OffsetY = min(max(st.OffsetY, 0), p.maxOff)
	current := c.currentItem(rn)
	switch o, ok := n.propInt("offset"); {
	case n.propBool("followTail"):
		st.OffsetY = p.maxOff
	case ok:
		st.OffsetY = o
	default:
		if o, ok := highlightScrollOffset(n, p); ok {
			st.OffsetY = o
		} else if span, ok := c.followSpan(p, current); ok {
			st = traits.ScrollReveal(st, cfg, span)
		}
	}
	offset := min(max(st.OffsetY, 0), p.maxOff)
	m := scrollMemo{offset: offset, key: key}
	if anchored {
		m.anchorID = c.pickAnchor(p, offset, current)
		m.anchorRel = p.sub.Rects[m.anchorID].Y - offset
	}
	c.r.rememberMemo(rn.id, m)
	return offset
}

// statelessOffset follows the tail, an explicit offset, or the highlight.
// Otherwise it reveals the focused descendant from offset zero.
func (c *ctx) statelessOffset(rn *rnode, p *scrollPlan) int {
	n := rn.n
	offset := 0
	switch o, ok := n.propInt("offset"); {
	case n.propBool("followTail"):
		offset = p.maxOff
	case ok:
		offset = o
	default:
		if o, ok := highlightScrollOffset(n, p); ok {
			offset = o
		} else if fr, ok := p.sub.Rects[c.b.focusID]; ok && c.b.focusID != "" {
			offset = min(max(0, fr.Y+fr.H-p.vh), fr.Y)
		}
	}
	offset = min(max(offset, 0), p.maxOff)
	if !IsSyntheticID(rn.id) {
		c.r.rememberScroll(rn.id, n.propString("scrollKey"), offset)
	}
	return offset
}

// highlightScrollOffset uses the same Markdown options and inner dimensions
// as drawLeaf. The solved child width is p.vw for a plain Markdown leaf.
func highlightScrollOffset(n *ViewNode, p *scrollPlan) (int, bool) {
	if !n.propBool("scrollToHighlight") {
		return 0, false
	}
	for _, child := range p.crn.kids {
		if child.n.Kind != KindMarkdown || child.n.propString("highlight") == "" {
			continue
		}
		rect := p.sub.InnerRects[child.id]
		line, ok := markdownHighlightLine(child.n.propString("markdown"), rect.W, markdownRenderOpts(child))
		if !ok || line >= rect.H {
			return 0, false
		}
		context, ok := n.propInt("highlightContextLines")
		if !ok {
			context = 3
		}
		matchY := rect.Y + line
		// Clamp before subtraction, so even extreme context values cannot wrap.
		switch {
		case context >= matchY:
			return 0, true
		case context <= matchY-p.maxOff:
			return p.maxOff, true
		default:
			return matchY - context, true
		}
	}
	return 0, false
}

// anchoredState moves st so memo's anchor item, found by ID in p, is drawn on
// the row it was drawn on last frame. A memo without an anchor, or one whose
// anchor is gone, keeps the remembered offset.
func anchoredState(st traits.ScrollState, cfg traits.ScrollConfig, p *scrollPlan, memo scrollMemo) traits.ScrollState {
	if memo.anchorID == "" {
		return st
	}
	if r, ok := p.sub.Rects[memo.anchorID]; ok {
		return traits.ScrollAnchor(st, cfg, r.Y, memo.anchorRel)
	}
	return st
}

// followSpan is the span a stateful container keeps in view: the focused
// unit, else the current item.
func (c *ctx) followSpan(p *scrollPlan, current string) (traits.ItemSpan, bool) {
	if span, ok := c.focusSpan(p); ok {
		return span, true
	}
	if current == "" {
		return traits.ItemSpan{}, false
	}
	return c.idSpan(p, current)
}

// currentItem returns the ID of rn's current item: the last descendant, in
// drawing order, whose anchor fact is true ("" when none or the fact name is
// empty).
func (c *ctx) currentItem(rn *rnode) string {
	fact := DefaultScrollAnchorFact
	if v, ok := rn.n.prop("anchorFact"); ok {
		fact, _ = v.(string)
	}
	if fact == "" {
		return ""
	}
	return lastWithFact(rn.n.Children, fact)
}

func lastWithFact(nodes []ViewNode, fact string) string {
	found := ""
	for i := range nodes {
		if nodes[i].ID != "" && nodes[i].Facts[fact] == true {
			found = nodes[i].ID
		}
		if id := lastWithFact(nodes[i].Children, fact); id != "" {
			found = id
		}
	}
	return found
}

// pickAnchor chooses the item p's offset is anchored to: the focus target,
// else current, when laid out directly in p, else the first leaf drawn at or
// below the window top ("" when none).
func (c *ctx) pickAnchor(p *scrollPlan, offset int, current string) string {
	for _, id := range []string{c.b.focusID, current} {
		if _, ok := p.sub.Rects[id]; ok && id != "" && !IsSyntheticID(id) {
			return id
		}
	}
	id, _ := topLeaf(p, p.crn, offset, "", 0)
	return id
}

// topLeaf returns the real-ID leaf below rn drawn highest inside p's window
// starting at offset, given the best (id, y) found so far.
func topLeaf(p *scrollPlan, rn *rnode, offset int, best string, bestY int) (string, int) {
	for _, k := range rn.kids {
		if len(k.kids) > 0 {
			best, bestY = topLeaf(p, k, offset, best, bestY)
			continue
		}
		r, ok := p.sub.Rects[k.id]
		if !ok || k.n.ID == "" || IsSyntheticID(k.id) || r.Y < offset || r.Y >= offset+p.vh {
			continue
		}
		if best == "" || r.Y < bestY {
			best, bestY = k.id, r.Y
		}
	}
	return best, bestY
}

// idSpan returns the vertical span of the descendant id in p's content
// coordinates: its rect when it is laid out directly in p, or else the visible
// part of it inside the nested scroll container that holds it.
func (c *ctx) idSpan(p *scrollPlan, id string) (traits.ItemSpan, bool) {
	if fr, ok := p.sub.Rects[id]; ok {
		return traits.ItemSpan{Y: fr.Y, H: fr.H}, true
	}
	inner := scrollHolding(p.crn, id)
	if inner == nil {
		return traits.ItemSpan{}, false
	}
	return c.nestedSpan(p, inner, func(ip *scrollPlan) (traits.ItemSpan, bool) { return c.idSpan(ip, id) })
}

// scrollHolding finds the nearest scroll container below rn whose content
// holds the node id.
func scrollHolding(rn *rnode, id string) *rnode {
	for _, k := range rn.kids {
		if k.n.Kind == KindScroll {
			if k.n.Find(id) != nil {
				return k
			}
			continue
		}
		if f := scrollHolding(k, id); f != nil {
			return f
		}
	}
	return nil
}

// focusSpan returns the focused unit's vertical span in p's content
// coordinates: the focused descendant's rect when it is laid out directly in
// p, or else the visible part of the focus inside the nested scroll container
// that holds it (using that container's own chosen offset).
func (c *ctx) focusSpan(p *scrollPlan) (traits.ItemSpan, bool) {
	if c.b.focusID == "" {
		return traits.ItemSpan{}, false
	}
	if fr, ok := p.sub.Rects[c.b.focusID]; ok {
		return traits.ItemSpan{Y: fr.Y, H: fr.H}, true
	}
	inner := focusedScroll(p.crn)
	if inner == nil {
		return traits.ItemSpan{}, false
	}
	return c.nestedSpan(p, inner, c.focusSpan)
}

// nestedSpan maps the span that find reports inside the nested scroll
// container inner to the visible part of it in p's content coordinates,
// using inner's own chosen offset.
func (c *ctx) nestedSpan(p *scrollPlan, inner *rnode, find func(*scrollPlan) (traits.ItemSpan, bool)) (traits.ItemSpan, bool) {
	ir, ok := p.sub.InnerRects[inner.id]
	if !ok {
		return traits.ItemSpan{}, false
	}
	ip := c.planScroll(inner, ir)
	if ip == nil {
		return traits.ItemSpan{}, false
	}
	s, ok := find(ip)
	if !ok {
		return traits.ItemSpan{}, false
	}
	y0 := max(s.Y-ip.offset, 0)
	y1 := min(s.Y+max(1, s.H)-ip.offset, ip.vh)
	if y1 <= y0 {
		return traits.ItemSpan{}, false
	}
	return traits.ItemSpan{Y: ir.Y + y0, H: y1 - y0}, true
}

// focusedScroll finds the nearest scroll container below rn that holds the
// focus target.
func focusedScroll(rn *rnode) *rnode {
	for _, k := range rn.kids {
		if !k.onFocus {
			continue
		}
		if k.n.Kind == KindScroll {
			return k
		}
		if f := focusedScroll(k); f != nil {
			return f
		}
	}
	return nil
}
