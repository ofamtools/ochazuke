package ui

import (
	"hash/fnv"
	"strconv"
	"strings"

	"ofam.dev/ochazuke/layout"
)

// Drawing trails: the one renderer of every region's breadcrumbs.
//
// Within one isolation scope, the outermost node with a Trail is a trail
// root. Each trail root draws exactly one trail: every crumb from the root
// down to the innermost node with a trail on the focus path inside it (the
// root's own crumbs when the focus is elsewhere). A trail of fewer than two
// crumbs is not drawn: nothing was drilled into. Placement header draws it
// as one line above the trail root (so moving the focus between nested
// regions never moves the layout); title writes it into the title of the
// nearest framed node at or above the innermost trail (header when there is
// none); off draws nothing. Crumbs collapse in the middle to "…" when the
// line is narrow.

// trailPlan is where the builder draws trails this frame.
type trailPlan struct {
	opts   TrailOptions
	header map[*ViewNode][]Crumb // node -> the trail drawn as a line above it
	title  map[*ViewNode][]Crumb // framed node -> the trail drawn as its title
}

func (b *builder) planTrails(root *ViewNode, opts TrailOptions) {
	b.trails = trailPlan{opts: opts}
	if opts.placement() == TrailOff {
		return
	}
	b.walkTrails(root, "~", nil, false)
}

// walkTrails finds the trail roots under n. frame is the nearest framed node
// at or above n; inTrail is set below a trail root of the same scope.
func (b *builder) walkTrails(n *ViewNode, path string, frame *ViewNode, inTrail bool) {
	if isOverlay(n) {
		inTrail = false
	}
	if framed, _ := chromeOf(n, b.dens); framed {
		frame = n
	}
	if !inTrail && len(n.TrailCrumbs()) > 0 {
		b.planTrail(n, path, frame)
		inTrail = true
	}
	for i := range n.Children {
		b.walkTrails(&n.Children[i], path+"/"+strconv.Itoa(i), frame, inTrail)
	}
}

// planTrail places the trail of the trail root n: it follows the focus path
// down from n (not into an overlay), gathering the crumbs of every node with
// a trail on the way, and noting the nearest frame for title placement.
func (b *builder) planTrail(n *ViewNode, path string, frame *ViewNode) {
	crumbs, titleFrame := n.TrailCrumbs(), frame
	cur, curPath := n, path
	for b.focusSet[nodeID(cur, curPath)] {
		next := b.focusChild(cur, curPath)
		if next < 0 {
			break
		}
		cur, curPath = &cur.Children[next], curPath+"/"+strconv.Itoa(next)
		if framed, _ := chromeOf(cur, b.dens); framed {
			frame = cur
		}
		if t := cur.TrailCrumbs(); len(t) > 0 {
			crumbs, titleFrame = append(crumbs[:len(crumbs):len(crumbs)], t...), frame
		}
	}
	if len(crumbs) < 2 {
		return
	}
	if b.trails.opts.placement() == TrailTitle && titleFrame != nil {
		if b.trails.title == nil {
			b.trails.title = map[*ViewNode][]Crumb{}
		}
		b.trails.title[titleFrame] = crumbs
		return
	}
	if b.trails.header == nil {
		b.trails.header = map[*ViewNode][]Crumb{}
	}
	b.trails.header[n] = crumbs
}

// focusChild is the index of n's child on the focus path (not an overlay),
// or -1.
func (b *builder) focusChild(n *ViewNode, path string) int {
	for i := range n.Children {
		k := &n.Children[i]
		if !isOverlay(k) && b.focusSet[nodeID(k, path+"/"+strconv.Itoa(i))] {
			return i
		}
	}
	return -1
}

// trailTitled returns n with its title replaced by the trail planned for it
// (a copy; its cache key moves with the title), or n.
func (b *builder) trailTitled(n *ViewNode, w int) *ViewNode {
	crumbs, ok := b.trails.title[n]
	if !ok {
		return n
	}
	cp := *n
	text, _ := trailLine(crumbs, b.trails.opts.separator(), max(0, w-4))
	cp.Title = text
	if cp.CacheKey != 0 {
		h := fnv.New64a()
		h.Write([]byte(text))
		cp.CacheKey ^= h.Sum64() | 1
	}
	return &cp
}

// buildTrailed builds n under a line drawing crumbs: a synthetic vstack
// taking n's place and constraints, with n (same ID, same tree path) filling
// what the line leaves.
func (b *builder) buildTrailed(n *ViewNode, path string, w, h int, crumbs []Crumb) (layout.Box, *rnode) {
	text, spans := trailLine(crumbs, b.trails.opts.separator(), w)
	line := &ViewNode{Kind: KindText, Props: map[string]any{"text": text, "spans": spans}}
	inner := *n
	inner.Box = layout.Constraints{Flex: 1, MinW: n.Box.MinW, MaxW: n.Box.MaxW, FixedW: n.Box.FixedW}

	wrapID := path + "#trail.region"
	wrap := &ViewNode{Kind: KindVStack, Box: n.Box}
	if wrap.Box.FixedH > 0 {
		wrap.Box.FixedH++
	}
	box := layout.Box{ID: wrapID, Kind: layout.BoxStack, Constraints: wrap.Box}
	rn := &rnode{n: wrap, id: wrapID, path: path, onFocus: b.focusSet[nodeID(n, path)]}

	lineID := path + "#trail"
	box.Children = append(box.Children, layout.Box{ID: lineID, Kind: layout.BoxLeaf, Constraints: layout.Constraints{FixedH: 1}})
	rn.kids = append(rn.kids, &rnode{n: line, id: lineID, path: lineID})

	cb, crn := b.build(&inner, path, w, max(0, h-1))
	box.Children = append(box.Children, cb)
	rn.kids = append(rn.kids, crn)
	return box, rn
}

// fixTrailHeight gives a measured child one more row for its trail line.
func (b *builder) fixHeight(cb *layout.Box, k *ViewNode, w int, force bool) {
	had := cb.Constraints.FixedH > 0
	fixHeight(cb, k, w, force, b.dens)
	if _, trailed := b.trails.header[k]; trailed && !had && cb.Constraints.FixedH > 0 {
		cb.Constraints.FixedH++
	}
}

// trailLine is the drawn trail within width w (no limit when w <= 0): the
// crumbs joined by sep, ancestors in crumb.ancestor, the current level in
// crumb.current, separators and the "…" of collapsed crumbs in crumb.sep.
// When the whole trail does not fit, crumbs after the root collapse to "…"
// from the middle out; then the root goes too; then the current label is cut.
func trailLine(crumbs []Crumb, sep string, w int) (string, []ToneSpan) {
	labels := TrailLabels(crumbs)
	join := " " + sep + " "
	seq := fitTrail(labels, join, w)
	var sb strings.Builder
	var spans []ToneSpan
	pos := 0
	add := func(s, tone string) {
		n := len([]rune(s))
		if n > 0 {
			spans = append(spans, ToneSpan{From: pos, To: pos + n, Tone: tone})
		}
		sb.WriteString(s)
		pos += n
	}
	for i, s := range seq {
		if i > 0 {
			add(join, "crumb.sep")
		}
		switch {
		case i == len(seq)-1:
			add(s, "crumb.current")
		case s == trailEllipsis:
			add(s, "crumb.sep")
		default:
			add(s, "crumb.ancestor")
		}
	}
	return sb.String(), spans
}

func fitTrail(labels []string, join string, w int) []string {
	fits := func(seq []string) bool { return w <= 0 || strW(strings.Join(seq, join)) <= w }
	if len(labels) == 0 || fits(labels) {
		return labels
	}
	last := labels[len(labels)-1]
	for tail := len(labels) - 2; tail >= 1; tail-- {
		seq := append([]string{labels[0], trailEllipsis}, labels[len(labels)-tail:]...)
		if fits(seq) {
			return seq
		}
	}
	if len(labels) > 1 {
		if seq := []string{labels[0], trailEllipsis, last}; len(labels) > 2 && fits(seq) {
			return seq
		}
		if seq := []string{trailEllipsis, last}; fits(seq) {
			return seq
		}
		return []string{trailEllipsis, truncate(last, max(1, w-strW(trailEllipsis+join)))}
	}
	return []string{truncate(last, w)}
}
