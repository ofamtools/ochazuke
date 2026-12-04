package tree

import (
	"strings"

	"ofam.dev/ochazuke/query"
	"ofam.dev/ochazuke/traits"
)

var (
	_ traits.Filterable     = (*Model)(nil)
	_ traits.FilterableNode = Node{}
)

// compiledFilter caches the last row query compiled by Filter so
// read/projection paths avoid recompiling on every frame while staying pure.
type compiledFilter struct {
	valid bool
	query string
	mode  traits.MatchMode
	rq    query.RowQuery
	err   string
}

// FilterableText returns the concatenated searchable text for n. If SearchText
// is pre-populated (e.g. "status:todo\ntitle:..."), it is returned directly;
// otherwise n synthesizes searchable text from its visible label, badges,
// metadata, scope, and ref.
func (n Node) FilterableText() string {
	if n.SearchText != "" {
		return n.SearchText
	}
	var parts []string
	if n.Label != "" {
		parts = append(parts, n.Label)
	}
	if n.Badge != "" {
		parts = append(parts, n.Badge)
	}
	for _, b := range n.Badges {
		if b.Text != "" {
			parts = append(parts, b.Text)
		}
	}
	for _, m := range n.Meta {
		if m.Text != "" {
			parts = append(parts, m.Text)
		}
	}
	if n.Scope != "" {
		parts = append(parts, "scope:"+n.Scope)
	}
	if n.Ref != nil {
		if n.Ref.Kind != "" {
			parts = append(parts, "kind:"+n.Ref.Kind)
		}
		if n.Ref.ID != "" {
			parts = append(parts, "id:"+n.Ref.ID)
		}
	}
	return strings.Join(parts, "\n")
}

// Filter applies query under mode as an explicit mutation without deleting
// underlying nodes, updates compiled matcher/error state, re-clamps selection
// and viewport offset, and reports whether at least one node remains visible.
func (m *Model) Filter(line string, mode traits.MatchMode) bool {
	m.Query = line
	if mode != "" {
		m.MatchMode = mode
	}
	rq := m.compileQuery()
	m.FilterErr = rq.Err()
	m.filter = compiledFilter{valid: true, query: m.Query, mode: m.MatchMode, rq: rq, err: rq.Err()}
	m.Offset = 0
	m.Clamp()
	m.landOnMatch()
	return len(m.Flatten()) > 0
}

// compileQuery compiles the "/" line through the row query every list
// shares: free text over each node's FilterableText, "field:value" over its
// Fields and Facts (QueryFields declared first).
func (m *Model) compileQuery() query.RowQuery {
	if !m.IsFiltered() {
		return query.RowQuery{}
	}
	fields := query.RowFieldDefs(m.Query, m.QueryFields, func(yield func(traits.RowSubject) bool) {
		var walk func(ns []Node) bool
		walk = func(ns []Node) bool {
			for i := range ns {
				if !yield(traits.RowSubject{Fields: ns[i].Fields, Facts: ns[i].Facts}) || !walk(ns[i].Children) {
					return false
				}
			}
			return true
		}
		walk(m.Nodes)
	})
	return query.CompileRowQuery(m.Query, m.MatchMode, "", fields)
}

// landOnMatch moves the selection to the first visible node that matches
// when the selected one is drawn only as context (an ancestor of matches,
// or a group node), so the cursor rests on a match after the filter
// narrows. A selection that matches stays.
func (m *Model) landOnMatch() {
	keep := m.keepFunc()
	if keep == nil {
		return
	}
	cur, ok := m.Focused()
	if ok && keep(cur.Node) {
		return
	}
	for _, r := range m.Flatten() {
		if !r.Draft && keep(r.Node) {
			m.SelectedID = r.ID
			m.Clamp()
			return
		}
	}
}

// SetQuery applies line using the tree's current MatchMode.
func (m *Model) SetQuery(line string) bool {
	return m.Filter(line, m.MatchMode)
}

// CycleMatchMode advances substring -> fuzzy -> regex and re-evaluates Filter.
func (m *Model) CycleMatchMode() {
	m.MatchMode = traits.CycleMatchMode(m.MatchMode, traits.FilterConfig{})
	m.Filter(m.Query, m.MatchMode)
}

func (m *Model) FilterQuery() string { return m.Query }

func (m *Model) FilterMode() traits.MatchMode {
	if m.MatchMode == "" {
		return traits.MatchSubstring
	}
	return m.MatchMode
}

// FilterError returns the active filter compilation error without mutating m.
func (m *Model) FilterError() string {
	return m.activeQuery().Err()
}

func (m *Model) IsFiltered() bool { return strings.TrimSpace(m.Query) != "" }

// activeQuery resolves the compiled row query for the current Query and
// MatchMode purely without mutating m. Callers that use Filter reuse the
// cached compilation; callers that assign public Query/MatchMode directly
// still get truthful results.
func (m *Model) activeQuery() query.RowQuery {
	if m.filter.valid && m.filter.query == m.Query && m.filter.mode == m.MatchMode {
		return m.filter.rq
	}
	return m.compileQuery()
}

// keepFunc is the node predicate of every narrowing in effect (the "/"
// line, RowFilter and the query spec), or nil when none narrows.
func (m *Model) keepFunc() func(Node) bool {
	if !m.narrowed() {
		return nil
	}
	rq := m.activeQuery()
	spec := m.specMatch()
	return func(nd Node) bool {
		s := nodeSubject(nd)
		return rq.Match(s) && m.RowFilter.Keep(s) && (spec == nil || spec(nd))
	}
}

// filteredRoots projects the visible node forest under m.Query and
// m.RowFilter purely without mutating m. When neither narrows, it returns
// m.activeRoots() directly with zero allocations. Otherwise a node stays
// visible if it passes both (its FilterableText matches the query and
// RowFilter keeps it) OR any descendant does, and its projected Children
// contain only visible descendants (never leaking non-matching children of a
// matched parent). With FlatMatches, the passing nodes are returned as
// childless roots in drawing order.
//
// Then the applied QueryState sorts siblings and adds group nodes (see
// shapeRoots); with no sort or group keys the forest is returned as is.
func (m *Model) filteredRoots() []Node {
	roots := m.activeRoots()
	keep := m.keepFunc()
	if keep == nil {
		return m.shapeRoots(roots, nil)
	}
	if m.FlatMatches {
		return m.shapeRoots(flatMatches(roots, keep, nil), nil)
	}
	return m.shapeRoots(filterNodeSlice(roots, keep), keep)
}

// narrowed reports whether the text query, RowFilter or the query spec's
// text and clauses narrow the nodes.
func (m *Model) narrowed() bool {
	return m.IsFiltered() || m.RowFilter.Active() || m.Spec.HasFilter()
}

// filterNodeSlice keeps the nodes that pass keep plus their ancestors, through
// the generic traits.FilterForest walk.
func filterNodeSlice(ns []Node, keep func(Node) bool) []Node {
	return traits.FilterForest(ns, keep,
		func(nd Node) []Node { return nd.Children },
		func(nd Node, kids []Node, _ traits.ForestMark) Node {
			nd.Children = kids
			return nd
		})
}

func flatMatches(ns []Node, keep func(Node) bool, out []Node) []Node {
	for _, nd := range ns {
		kids := nd.Children
		if keep(nd) {
			nd.Children = nil
			out = append(out, nd)
		}
		out = flatMatches(kids, keep, out)
	}
	return out
}
