package traits

// ForestMark tells a FilterForest rebuild why a node was kept: SelfMatch
// when the node itself matched, Context when it was kept only because a
// descendant matched (an ancestor drawn for context).
type ForestMark struct {
	SelfMatch bool
	Context   bool
}

// FilterForest is the one keep-ancestors walk for any node type. A node is
// kept when match reports true for it or for any descendant; children
// returns a node's children; rebuild returns the kept node with kids, its
// kept children (only the matching ones and their ancestors), and why it was
// kept. A rebuild that wants a matching node's whole subtree uses
// children(n) instead of kids when mark.SelfMatch is set.
//
// FilterForest never mutates nodes; it returns nil when nothing matches.
func FilterForest[N any](nodes []N, match func(N) bool, children func(N) []N, rebuild func(n N, kids []N, mark ForestMark) N) []N {
	var out []N
	for _, n := range nodes {
		kids := FilterForest(children(n), match, children, rebuild)
		self := match(n)
		if !self && len(kids) == 0 {
			continue
		}
		out = append(out, rebuild(n, kids, ForestMark{SelfMatch: self, Context: !self}))
	}
	return out
}
