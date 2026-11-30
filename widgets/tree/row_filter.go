package tree

import "ofam.dev/ochazuke/traits"

var _ traits.RowFilterable = (*Model)(nil)

// SetRowFilter implements traits.RowFilterable: it sets the node predicate,
// resets the viewport offset and re-clamps the selection, as a new text
// query does.
func (m *Model) SetRowFilter(f traits.RowFilter) {
	m.RowFilter = f
	m.Offset = 0
	m.Clamp()
}

// ActiveRowFilter implements traits.RowFilterable.
func (m *Model) ActiveRowFilter() traits.RowFilter { return m.RowFilter }

// nodeSubject returns what a row predicate sees of nd: its ID, Ref, Scope,
// Facts and FilterableText.
func nodeSubject(nd Node) traits.RowSubject {
	return traits.RowSubject{ID: nd.ID, Ref: nd.Ref, Scope: nd.Scope, Facts: nd.Facts, Text: nd.FilterableText()}
}

// rowFilterFacts reports RowFilter facts over the active (hoisted) forest:
// matches counts the nodes RowFilter keeps on its own, total every node.
func (m *Model) rowFilterFacts() map[string]any {
	matches, total := 0, 0
	if m.RowFilter.Active() {
		roots := m.activeRoots()
		matches, total = countKept(roots, m.RowFilter), countDescendants(roots)
	}
	f := traits.RowFilterFacts(m.RowFilter, matches, total)
	f["rowFilterFlat"] = m.RowFilterFlat
	return f
}

func countKept(ns []Node, f traits.RowFilter) int {
	n := 0
	for _, nd := range ns {
		if f.Keep(nodeSubject(nd)) {
			n++
		}
		n += countKept(nd.Children, f)
	}
	return n
}
