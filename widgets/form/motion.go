package form

import (
	"strconv"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/traits"
)

// Object motions: the form's nav rows as traits.MotionNodes, so `}` / `{`
// (motion.block.*, motion.object.* with object "block" or "section") step
// through traits.MotionStep like every other widget's. A row's block is the
// form's natural unit around it:
//
//   - grouped form (GroupBy): the group the row sits directly under, at any
//     nesting level; a header belongs to its own group. Blocks follow drawing
//     order, so `}` lands on the next group header (a child group's header
//     too) and `{` on the current group's header, then the previous one's. A
//     folded group is its header row alone, so it is stepped over as one row.
//     The section is the top-level group above the row.
//   - flat form: the repeatable field the row belongs to (its items and its
//     "+ Add" row). Plain fields and the Submit row belong to no block, so a
//     flat form without repeatable fields has no blocks: `}` / `{` are
//     handled, move nothing, and atLastBlock / atFirstBlock say so.

// motionConfig is the form's object-motion configuration (no wrap).
var motionConfig = traits.MotionConfig{DefaultObject: traits.ObjectBlock, SectionObject: traits.ObjectSection}

// motionKinds are the object kinds the form's MotionNodes carry.
var motionKinds = map[string]bool{traits.ObjectBlock: true, traits.ObjectSection: true}

// MotionNodes returns one traits.MotionNode per nav row, in drawing order,
// with the row's block and section (see above). Span.Y is the nav row.
func (m *Model) MotionNodes() []traits.MotionNode {
	rows := m.navRows()
	top := map[string]string{}
	if gs := m.outline(m.shownIndices()); gs != nil {
		for _, g := range gs {
			top[g.name] = g.name
			if up := ancestors(gs, g.name); len(up) > 0 {
				top[g.name] = up[len(up)-1]
			}
		}
	}
	out := make([]traits.MotionNode, len(rows))
	group := ""
	for i, r := range rows {
		id := strconv.Itoa(i)
		n := traits.MotionNode{ID: id, Span: traits.ItemSpan{ID: id, Y: i, H: 1}, Objects: map[string]string{}}
		switch {
		case r.Kind == rowGroup:
			group = r.Group
		case r.Kind == rowSubmit:
			group = ""
		}
		switch {
		case group != "":
			n.Objects[traits.ObjectBlock] = group
			n.Objects[traits.ObjectSection] = top[group]
		case r.Kind == rowItem || r.Kind == rowAdd:
			n.Objects[traits.ObjectBlock] = "field:" + m.Specs[r.SpecIdx].Name
		}
		out[i] = n
	}
	return out
}

// stepBlock runs the object motions (motion.block.*, motion.object.next and
// .prev) of a kind the rows carry through traits.MotionStep, moving the
// active row and releasing a held offset. Other object motions
// (motion.object.select, motion.same.*) are left to the host.
func (m *Model) stepBlock(cmd core.Command) bool {
	kind, ok := traits.MotionObjectKind(cmd, motionConfig)
	if !ok || !motionKinds[kind] || cmd.ID == traits.CmdMotionObjectSelect {
		return false
	}
	target, _, _, _ := traits.MotionStep(m.MotionNodes(), m.ActiveIdx, motionConfig, cmd)
	if target != m.ActiveIdx {
		m.move(target)
	}
	m.Offset, m.OffsetHeld = m.viewportState().Offset, false
	return true
}

// blockFacts are the block and section edge facts of the active row.
func (m *Model) blockFacts() map[string]any {
	return traits.MotionEdgeFacts(m.MotionNodes(), m.ActiveIdx, motionConfig)
}
