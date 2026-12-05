package tree

import (
	"slices"

	"ofam.dev/ochazuke/query"
)

// Group placements: where a tree's virtual group nodes go.
const (
	// GroupPlaceParent groups each parent's children under that parent; the
	// tree keeps its shape.
	GroupPlaceParent = "parent"
	// GroupPlaceRoot puts the groups at the top, each holding the matching
	// nodes (without their children) with their ancestor path as meta.
	GroupPlaceRoot = "root"
)

// QueryState is the field query applied to a tree, embedded in Model:
//
//   - Spec's text and clauses narrow the nodes, keeping the ancestors of
//     matches (traits.FilterForest), on top of Query and RowFilter;
//   - Spec's sort keys order siblings within each parent (with none, the
//     tree's own order);
//   - Spec's group keys add virtual group nodes, placed by GroupPlacement.
//
// QueryFields declares the fields; with none, the tree offers "label" and
// the keys of its nodes' Fields (QueryFieldDefs). The zero value changes
// nothing.
type QueryState struct {
	Spec           query.Spec
	QueryFields    []query.FieldDef
	GroupPlacement string // GroupPlaceParent ("" means parent) or GroupPlaceRoot
	// ShowEmptyGroups draws a group level's listed values (query.Key.Values)
	// that no node has as empty groups; off, they are skipped.
	ShowEmptyGroups bool
}

// SetQuerySpec applies spec over fields (nil: derive them from the nodes),
// resets the viewport offset and re-clamps the selection.
func (m *Model) SetQuerySpec(spec query.Spec, fields []query.FieldDef) {
	m.Spec = spec.Clone()
	m.QueryFields = slices.Clone(fields)
	m.Offset = 0
	m.Clamp()
	m.landOnMatch()
}

// SetGroupPlacement sets where group nodes go (GroupPlaceParent or
// GroupPlaceRoot) and re-clamps the selection.
func (m *Model) SetGroupPlacement(placement string) {
	m.GroupPlacement = placement
	m.Clamp()
}

// SetShowEmptyGroups sets whether listed group values with no nodes are
// drawn as empty groups, and re-clamps the selection.
func (m *Model) SetShowEmptyGroups(show bool) {
	m.ShowEmptyGroups = show
	m.Clamp()
}

// QuerySpec returns the applied spec.
func (m *Model) QuerySpec() query.Spec { return m.Spec.Clone() }

// groupPlacement is the effective placement ("" reads as parent).
func (m *Model) groupPlacement() string {
	if m.GroupPlacement == GroupPlaceRoot {
		return GroupPlaceRoot
	}
	return GroupPlaceParent
}

// QueryFieldDefs returns the declared fields, or when none are declared
// "label" followed by every key of the nodes' Fields in first-seen order.
func (m *Model) QueryFieldDefs() []query.FieldDef {
	if len(m.QueryFields) > 0 {
		return m.QueryFields
	}
	defs := []query.FieldDef{{Name: "label"}}
	seen := map[string]bool{"label": true}
	var walk func(ns []Node)
	walk = func(ns []Node) {
		for i := range ns {
			keys := make([]string, 0, len(ns[i].Fields))
			for k := range ns[i].Fields {
				if !seen[k] {
					keys = append(keys, k)
				}
			}
			slices.Sort(keys)
			for _, k := range keys {
				seen[k] = true
				defs = append(defs, query.FieldDef{Name: k})
			}
			walk(ns[i].Children)
		}
	}
	walk(m.Nodes)
	return defs
}

// NodeGetter answers a query field for nd: a key of nd.Fields, else the
// node's own "label" and "id", and for query.AnyField the node's
// FilterableText and every field value.
func NodeGetter(nd Node) query.Getter {
	return func(field string) query.Value {
		if v, ok := nd.Fields[field]; ok {
			return query.Of(v)
		}
		switch field {
		case "label":
			return query.Text(nd.Label)
		case "id":
			return query.Text(nd.ID)
		case query.AnyField:
			v := query.Text(nd.FilterableText())
			for _, x := range nd.Fields {
				v.Texts = append(v.Texts, query.Of(x).Texts...)
			}
			return v
		}
		return query.Value{}
	}
}

// specMatch returns the node predicate of the spec's text and clauses, or
// nil when they do not narrow.
func (m *Model) specMatch() func(Node) bool {
	if !m.Spec.HasFilter() {
		return nil
	}
	c := query.Compile(m.Spec, m.QueryFieldDefs())
	return func(nd Node) bool { return c.Match(NodeGetter(nd)) }
}

// shaped reports whether the spec sorts or groups.
func (m *Model) shaped() bool { return len(m.Spec.Sort) > 0 || len(m.Spec.Group) > 0 }

// queryFacts are the tree's query facts for the focused row: queried,
// hasQueryFilter, sortCount, groupCount, groupPlacement, and queryGroup
// (the row is a virtual group node).
func (m *Model) queryFacts(row VisibleRow, ok bool) map[string]any {
	isGroup := false
	if ok {
		isGroup, _ = row.Node.Facts["queryGroup"].(bool)
	}
	return map[string]any{
		"queried":        !m.Spec.IsEmpty(),
		"hasQueryFilter": m.Spec.HasFilter(),
		"sortCount":      len(m.Spec.Sort),
		"groupCount":     len(m.Spec.Group),
		"groupPlacement": m.groupPlacement(),
		"queryGroup":     isGroup,
	}
}

// unfilteredRoots retains the base group's IDs even when narrowing excludes
// those groups from the current projection.
func (m *Model) unfilteredRoots() []Node {
	return m.shapeRoots(m.activeRoots(), nil)
}

// projectedGroupIDs returns the IDs of the virtual group nodes the current
// projection draws, so folds on them survive SetNodes and close-all.
func (m *Model) projectedGroupIDs(project func() []Node) []string {
	if len(m.Spec.Group) == 0 {
		return nil
	}
	var ids []string
	var walk func(ns []Node)
	walk = func(ns []Node) {
		for i := range ns {
			if g, _ := ns[i].Facts["queryGroup"].(bool); g {
				ids = append(ids, ns[i].ID)
			}
			walk(ns[i].Children)
		}
	}
	walk(project())
	return ids
}
