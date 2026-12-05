package ui

import "strings"

// Outline rails: the look a tree and a Markdown document share when drawn
// as nested sections. A section at depth d (0 = outermost) has the tone
// tones[min(d, len-1)]; the rows inside it draw one rail ("│ ") per
// enclosing section, each in that section's tone. One painter serves both
// renderers (draw_tree.go, markdown_interactive.go).

// Guide styles: the "guideStyle" prop of a ui.KindTree node.
const (
	// GuideBranch draws "├─ " and "└─ " branch guides (the "guides" default).
	GuideBranch = "branch"
	// GuideBar draws one rail "│ " per enclosing branch, in that branch's
	// tone.
	GuideBar = "bar"
	// GuideNone indents by two spaces per depth.
	GuideNone = "none"
)

// Heading layouts: the "headingLayout" prop of a ui.KindMarkdown node.
const (
	// HeadingFlat draws headings and their content at the left edge.
	HeadingFlat = "flat"
	// HeadingOutline indents each section's content by its heading depth
	// and draws the outline rails in the heading tones.
	HeadingOutline = "outline"
)

// railGlyph is one rail; railW is its width.
const (
	railGlyph = "│ "
	railW     = 2
)

// HeadingTones are the Markdown heading tones by depth: heading.1 to
// heading.6.
var HeadingTones = []string{"heading.1", "heading.2", "heading.3", "heading.4", "heading.5", "heading.6"}

// DepthTone is tones[min(depth, len-1)], or "" when tones is empty.
func DepthTone(tones []string, depth int) string {
	if len(tones) == 0 {
		return ""
	}
	return tones[min(max(depth, 0), len(tones)-1)]
}

// TreeGapBefore reports whether a tree row gets a blank spacer row above
// it: with gapTopLevel, a top-level row after the first; with gapBranches,
// a row after the first of its siblings when it or the sibling before it
// has children (a blank line between sections, and after a section ends).
// The renderer and the tree widget's row math both use it.
func TreeGapBefore(gapTopLevel, gapBranches bool, depth, index int, branch, prevBranch bool) bool {
	if index == 0 {
		return false
	}
	return (gapTopLevel && depth == 0) || (gapBranches && (branch || prevBranch))
}

// railTones are the tones of the rails of a row at depth: one per enclosing
// section, each its depth tone, "border" when tones is empty.
func railTones(tones []string, depth int) []string {
	out := make([]string, depth)
	for d := range out {
		out[d] = toneOr(DepthTone(tones, d), "border")
	}
	return out
}

// paintRails draws one rail per tone; bg, when set, is the row background
// a tone without one takes.
func (s *styler) paintRails(tones []string, bg string) string {
	var sb strings.Builder
	for _, t := range tones {
		sb.WriteString(s.paint(railGlyph, withBg(s.tone(t), bg)))
	}
	return sb.String()
}

// treeLook is a tree node's outline look, from its props: guideStyle (or,
// unset, guides: branch or none), branchTones, branchGlyphs, gapTopLevel
// and gapBranches. The zero props give today's look.
type treeLook struct {
	guide       string
	tones       []string
	glyphs      []string
	gapTop      bool
	gapBranches bool
}

func treeLookOf(n *ViewNode) treeLook {
	l := treeLook{
		guide:       n.propString("guideStyle"),
		gapTop:      n.propBool("gapTopLevel"),
		gapBranches: n.propBool("gapBranches"),
	}
	l.tones, _ = propDecode[[]string](n, "branchTones")
	l.glyphs, _ = propDecode[[]string](n, "branchGlyphs")
	if l.guide == "" {
		l.guide = GuideNone
		if n.propBoolDefault("guides", true) {
			l.guide = GuideBranch
		}
	}
	return l
}

// prefix is the guide text before a row's marker at depth (cont is the
// branch guides' continuation of the ancestors), its width, and with bar
// guides the tone of each rail.
func (l treeLook) prefix(depth int, last bool, cont string) (string, int, []string) {
	switch {
	case depth == 0:
		return "", 0, nil
	case l.guide == GuideBar:
		return strings.Repeat(railGlyph, depth), railW * depth, railTones(l.tones, depth)
	case l.guide == GuideBranch && last:
		return cont + "└─ ", 3 * depth, nil
	case l.guide == GuideBranch:
		return cont + "├─ ", 3 * depth, nil
	}
	return spaces(2 * depth), 2 * depth, nil
}

// branch applies the branch look to a row with children at depth: its
// depth tone (replacing the row's tone and row token) and its depth glyph
// (replacing the icon).
func (l treeLook) branch(r *treeRow, depth int) {
	if t := DepthTone(l.tones, depth); t != "" {
		r.tone, r.rowToken = t, ""
	}
	if g := DepthTone(l.glyphs, depth); g != "" {
		r.icon, r.iconTone = g, ""
	}
}

// paintTreePrefix draws a row's guide prefix: its rails in their own tones
// (on bg), or the guide text in ts.
func (c *ctx) paintTreePrefix(r *treeRow, ts ToneStyle, bg string) string {
	if len(r.rails) > 0 {
		return c.st.paintRails(r.rails, bg)
	}
	if r.prefix == "" {
		return ""
	}
	return c.st.paint(r.prefix, ts)
}

// outlineMarks records, for a Markdown document drawn with the outline
// heading layout, the section depth from each output line on.
type outlineMarks struct {
	on    bool
	from  []int
	depth []int
}

// at notes that lines from line on belong to depth.
func (o *outlineMarks) at(line, depth int) {
	if !o.on {
		return
	}
	if n := len(o.from); n > 0 && o.from[n-1] == line {
		o.depth[n-1] = depth
		return
	}
	o.from = append(o.from, line)
	o.depth = append(o.depth, depth)
}

// width is the text width left at depth.
func (o *outlineMarks) width(w, depth int) int {
	if !o.on {
		return w
	}
	return max(1, w-railW*depth)
}

// apply prefixes each line with the rails of its depth, in the heading
// tones.
func (o *outlineMarks) apply(st *styler, lines []string) []string {
	if !o.on {
		return lines
	}
	m := 0
	for i := range lines {
		for m+1 < len(o.from) && o.from[m+1] <= i {
			m++
		}
		if len(o.from) == 0 || o.from[m] > i || o.depth[m] == 0 {
			continue
		}
		lines[i] = st.paintRails(railTones(HeadingTones, o.depth[m]), "") + lines[i]
	}
	return lines
}
