package ui

import (
	"strings"

	"ofam.dev/ochazuke/layout"
)

// Drawn items: the rows, entries and fields a leaf drawer places inside its
// node. Each drawer notes an item's index (in the node's own cursor space)
// and its output line while it draws; drawLeaf turns the notes into screen
// cells and Render hands them out as layout.Solved.Items, so a row is as
// addressable on screen as a node is (focus hints, pickers, hit maps).

// itemLine is one item a leaf drawer put on line `line` of its output.
type itemLine struct {
	index, line int
	text        string
}

// leafItems collects the notes of the leaf being drawn.
type leafItems struct {
	cursor int
	lines  []itemLine
}

// noteCursor records the drawn leaf's cursor (selected row, active field).
func (c *ctx) noteCursor(cur int) {
	if c.leaf != nil {
		c.leaf.cursor = cur
	}
}

// noteItem records that item index starts on output line line.
func (c *ctx) noteItem(index, line int, text string) {
	if c.leaf != nil {
		first, _, _ := strings.Cut(strings.TrimSpace(text), "\n")
		c.leaf.lines = append(c.leaf.lines, itemLine{index: index, line: line, text: first})
	}
}

// keepItems turns the notes of leaf rn, drawn into the local inner rect ir,
// into an ItemSet in solved coordinates. Lines outside ir are dropped.
func (c *ctx) keepItems(rn *rnode, ir layout.Rect, notes *leafItems) {
	if notes == nil || len(notes.lines) == 0 || IsSyntheticID(rn.id) {
		return
	}
	set := layout.ItemSet{Cursor: notes.cursor}
	for _, l := range notes.lines {
		if l.line < 0 || l.line >= ir.H {
			continue
		}
		set.Items = append(set.Items, layout.Item{
			Index: l.index,
			Rect:  layout.Rect{X: ir.X + c.ox, Y: ir.Y + c.oy + l.line, W: ir.W, H: 1},
			Text:  l.text,
		})
	}
	if len(set.Items) == 0 {
		return
	}
	if c.items == nil {
		c.items = map[string]layout.ItemSet{}
	}
	c.items[rn.id] = set
}

// mergeItems copies src into c.items, moved by (dx, dy). With clip set, an
// item whose first line falls outside clip is dropped and the rest are
// clipped to it.
func (c *ctx) mergeItems(src map[string]layout.ItemSet, dx, dy int, clip *layout.Rect) {
	for id, set := range src {
		out := layout.ItemSet{Cursor: set.Cursor}
		for _, it := range set.Items {
			r := layout.Rect{X: it.Rect.X + dx, Y: it.Rect.Y + dy, W: it.Rect.W, H: it.Rect.H}
			if clip != nil {
				cr, ok := clipRect(r, *clip)
				if !ok || cr.Y != r.Y {
					continue
				}
				r = cr
			}
			it.Rect = r
			out.Items = append(out.Items, it)
		}
		if len(out.Items) == 0 {
			continue
		}
		if c.items == nil {
			c.items = map[string]layout.ItemSet{}
		}
		c.items[id] = out
	}
}

// relativeItems returns src moved to be relative to the solved origin
// (ox, oy) of the subtree that drew it, for the subtree cache.
func relativeItems(src map[string]layout.ItemSet, ox, oy int) map[string]layout.ItemSet {
	if len(src) == 0 {
		return nil
	}
	out := make(map[string]layout.ItemSet, len(src))
	for id, set := range src {
		rel := layout.ItemSet{Cursor: set.Cursor, Items: make([]layout.Item, len(set.Items))}
		for i, it := range set.Items {
			it.Rect.X -= ox
			it.Rect.Y -= oy
			rel.Items[i] = it
		}
		out[id] = rel
	}
	return out
}
