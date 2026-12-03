package form

import "strings"

// The outline of a grouped form. Each GroupBy value names a chain rule: the
// group keys a field name sits in, from the outermost in. The fields that
// VisibleWhen shows build a trie of those keys; a key becomes a header when
// fields sit directly under it or when more than one child key holds fields,
// so a chain with one child and no fields of its own collapses into its child
// (a radix tree). Headers nest under the nearest header above them, one
// level each, at any depth. Each header lists the fields directly under it,
// then its child headers. The filter only prunes: the outline's shape comes
// from the visible fields, and a header with no matching field in its
// subtree is left out, while one with any matching descendant stays.

// groupChains maps each grouping GroupBy value to its chain rule. A value
// not in the map is flat.
var groupChains = map[string]func(name string) []string{
	GroupPrefix:     firstSegment,
	GroupPrefixFull: dottedPrefixes,
}

// firstSegment is the GroupPrefix chain: the text before the first ".", or
// the whole name when it has no dot.
func firstSegment(name string) []string {
	g, _, _ := strings.Cut(name, ".")
	return []string{g}
}

// dottedPrefixes is the GroupPrefixFull chain: every prefix of name that ends
// in a dot ("a.b.c" gives "a.", "a.b."), or the whole name when it has no dot.
func dottedPrefixes(name string) []string {
	var out []string
	for i := range len(name) {
		if name[i] == '.' {
			out = append(out, name[:i+1])
		}
	}
	if len(out) == 0 {
		return []string{name}
	}
	return out
}

// outlineGroup is one header of the outline, in drawing order.
type outlineGroup struct {
	name   string // the group key, which is also the header text
	parent string // key of the enclosing header, "" at the top level
	level  int    // nesting depth, 0 at the top level
	direct []int  // spec indices of the shown fields directly under the header
	count  int    // shown fields under the header, descendants included
}

type outlineNode struct {
	key      string
	children []*outlineNode
	direct   []int
}

func (m *Model) grouped() bool { return groupChains[m.GroupBy] != nil }

// fieldGroup returns the key of the header field idx sits directly under.
func (m *Model) fieldGroup(idx int) string {
	chain := groupChains[m.GroupBy](m.Specs[idx].Name)
	return chain[len(chain)-1]
}

// outline returns the headers of a grouped form in drawing order, each with
// the fields of shown directly under it, or nil when the form is flat.
func (m *Model) outline(shown []int) []outlineGroup {
	chainOf := groupChains[m.GroupBy]
	if chainOf == nil {
		return nil
	}
	root := m.outlineTrie(chainOf)
	isShown := make(map[int]bool, len(shown))
	for _, i := range shown {
		isShown[i] = true
	}
	var out []outlineGroup
	var walk func(n *outlineNode, parent string, level int)
	walk = func(n *outlineNode, parent string, level int) {
		if len(n.direct) == 0 && len(n.children) < 2 {
			for _, c := range n.children {
				walk(c, parent, level)
			}
			return
		}
		g := outlineGroup{name: n.key, parent: parent, level: level, count: shownUnder(n, isShown)}
		if g.count == 0 {
			return
		}
		for _, i := range n.direct {
			if isShown[i] {
				g.direct = append(g.direct, i)
			}
		}
		out = append(out, g)
		for _, c := range n.children {
			walk(c, n.key, level+1)
		}
	}
	for _, c := range root.children {
		walk(c, "", 0)
	}
	return out
}

// outlineTrie builds the trie of the group keys of the visible fields: each
// field sits under the last key of its chain.
func (m *Model) outlineTrie(chainOf func(string) []string) *outlineNode {
	root := &outlineNode{}
	nodes := map[string]*outlineNode{}
	for _, i := range m.VisibleIndices() {
		at := root
		for _, k := range chainOf(m.Specs[i].Name) {
			n := nodes[k]
			if n == nil {
				n = &outlineNode{key: k}
				nodes[k] = n
				at.children = append(at.children, n)
			}
			at = n
		}
		at.direct = append(at.direct, i)
	}
	return root
}

func shownUnder(n *outlineNode, isShown map[int]bool) int {
	c := 0
	for _, i := range n.direct {
		if isShown[i] {
			c++
		}
	}
	for _, ch := range n.children {
		c += shownUnder(ch, isShown)
	}
	return c
}

// lastDescendant returns the index in gs of the last header under gs[k] (k
// itself when it has none), so a fold of gs[k] skips through it.
func lastDescendant(gs []outlineGroup, k int) int {
	j := k
	for j+1 < len(gs) && gs[j+1].level > gs[k].level {
		j++
	}
	return j
}

// ancestors returns the keys of the headers enclosing group g, nearest first.
func ancestors(gs []outlineGroup, g string) []string {
	parent := make(map[string]string, len(gs))
	for _, h := range gs {
		parent[h.name] = h.parent
	}
	var out []string
	for p := parent[g]; p != ""; p = parent[p] {
		out = append(out, p)
	}
	return out
}

// fieldLabels returns the "labels" prop: with GroupShortLabels, each grouped
// field's name without its header's key and the dot after it ("db.path"
// under "db." draws as "path"). A name the trim would empty keeps its full
// text. It returns nil when nothing is relabelled.
func (m *Model) fieldLabels(gs []outlineGroup) map[string]string {
	if !m.GroupShortLabels {
		return nil
	}
	var out map[string]string
	for _, g := range gs {
		for _, i := range g.direct {
			name := m.Specs[i].Name
			label := strings.TrimPrefix(strings.TrimPrefix(name, g.name), ".")
			if label == "" || label == name {
				continue
			}
			if out == nil {
				out = map[string]string{}
			}
			out[name] = label
		}
	}
	return out
}
