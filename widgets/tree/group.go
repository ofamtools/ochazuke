package tree

import (
	"slices"
	"strconv"
	"strings"

	"ofam.dev/ochazuke/query"
	"ofam.dev/ochazuke/ui"
)

// GroupToken is the theme token of a virtual group node's row.
const GroupToken = "query.group"

// GroupIcon is the icon drawn before a virtual group node's label.
const GroupIcon = "⊞"

// GroupNodeID returns the ID of the virtual group node for field=key under
// parent: "group:<field>=<value>@<parent>" (parent "" at the top).
func GroupNodeID(field, key, parent string) string {
	return "group:" + field + "=" + key + "@" + parent
}

// shaper sorts siblings and builds group nodes for one projection. seen
// tracks node IDs already placed, so a node that lands in several groups
// (a multi-valued field) gets a distinct ID for each extra copy.
type shaper struct {
	spec  query.Spec
	defs  map[string]query.FieldDef
	order query.Compiled // sort and group keys only: never filters
	seen  map[string]bool
	// showEmpty draws a level's listed values that no node has as empty
	// groups (Model.ShowEmptyGroups).
	showEmpty bool
}

func (m *Model) newShaper() *shaper {
	defs := m.QueryFieldDefs()
	return &shaper{
		spec:  m.Spec,
		defs:  query.Fields(defs),
		order: query.Compile(query.Spec{Sort: m.Spec.Sort, Group: m.Spec.Group}, defs),
		seen:  map[string]bool{},

		showEmpty: m.ShowEmptyGroups,
	}
}

// shapeRoots sorts and groups the (already filtered) roots. keep is the
// filter predicate (nil: everything matches); root placement lists only the
// nodes it keeps.
func (m *Model) shapeRoots(roots []Node, keep func(Node) bool) []Node {
	if !m.shaped() {
		return roots
	}
	s := m.newShaper()
	if len(m.Spec.Group) > 0 && m.groupPlacement() == GroupPlaceRoot {
		flat := flatWithPath(roots, keep, nil, nil)
		return s.group(s.sorted(flat), 0, "")
	}
	return s.siblings(roots, "")
}

// siblings shapes one sibling list and, depth first, every list below it.
func (s *shaper) siblings(ns []Node, parent string) []Node {
	if len(ns) == 0 {
		return ns
	}
	out := slices.Clone(ns)
	for i := range out {
		out[i].Children = s.siblings(out[i].Children, out[i].ID)
	}
	return s.group(s.sorted(out), 0, parent)
}

// sorted orders ns stably by the spec's group directions and sort keys.
func (s *shaper) sorted(ns []Node) []Node {
	if len(ns) < 2 || len(s.spec.SortKeys()) == 0 {
		return ns
	}
	out := slices.Clone(ns)
	slices.SortStableFunc(out, func(a, b Node) int {
		ga, gb := NodeGetter(a), NodeGetter(b)
		switch {
		case s.order.Less(ga, gb):
			return -1
		case s.order.Less(gb, ga):
			return 1
		}
		return 0
	})
	return out
}

// bucket is one group being built: its key and the nodes in it.
type bucket struct {
	key   string
	nodes []Node
}

// group wraps ns in virtual group nodes for group level and the levels
// below it. A level whose field no node in ns has is skipped, so a sibling
// list with nothing to group by (for example projects above tasks grouped
// by status) keeps its shape. Groups come in first-seen order, by key when
// the level sets a direction, or in the listed order when the level lists
// values (a node with none of them goes to the no-value group); the group
// of nodes with no value is last.
func (s *shaper) group(ns []Node, level int, parent string) []Node {
	if len(ns) == 0 {
		return ns
	}
	if level >= len(s.spec.Group) {
		out := make([]Node, len(ns))
		for i, nd := range ns {
			out[i] = s.place(nd, parent)
		}
		return out
	}
	key := s.spec.Group[level]
	if !slices.ContainsFunc(ns, func(nd Node) bool { return !NodeGetter(nd)(key.Field).IsEmpty() }) {
		return s.group(ns, level+1, parent)
	}
	var buckets []bucket
	at := map[string]int{}
	add := func(k string) int {
		b, ok := at[k]
		if !ok {
			b = len(buckets)
			at[k] = b
			buckets = append(buckets, bucket{key: k})
		}
		return b
	}
	if s.showEmpty {
		for _, v := range key.Values {
			add(v)
		}
	}
	for _, nd := range ns {
		for _, k := range key.GroupKeys(NodeGetter(nd)(key.Field).Texts) {
			b := add(k)
			buckets[b].nodes = append(buckets[b].nodes, nd)
		}
	}
	s.sortBuckets(buckets, key)
	out := make([]Node, 0, len(buckets))
	for _, b := range buckets {
		id := GroupNodeID(key.Field, b.key, parent)
		out = append(out, s.groupNode(id, key, b.key, len(b.nodes), s.group(b.nodes, level+1, id)))
	}
	return out
}

// sortBuckets orders buckets by the level's listed values, or by key when
// the level sets a direction (query.Key.CompareGroups), and moves the
// no-value bucket last.
func (s *shaper) sortBuckets(buckets []bucket, key query.Key) {
	slices.SortStableFunc(buckets, func(a, b bucket) int { return key.CompareGroups(a.key, b.key) })
	slices.SortStableFunc(buckets, func(a, b bucket) int {
		return boolOrder(a.key == "") - boolOrder(b.key == "")
	})
}

func boolOrder(b bool) int {
	if b {
		return 1
	}
	return 0
}

// place returns nd as drawn under parent: the first copy of a node keeps
// its ID; a further copy (a multi-valued field put it in several groups)
// gets its ID and its descendants' IDs suffixed with "@<parent>".
func (s *shaper) place(nd Node, parent string) Node {
	if !s.seen[nd.ID] {
		s.seen[nd.ID] = true
		return nd
	}
	return rekey(nd, "@"+parent)
}

func rekey(nd Node, suffix string) Node {
	nd.ID += suffix
	if len(nd.Children) > 0 {
		kids := make([]Node, len(nd.Children))
		for i, c := range nd.Children {
			kids[i] = rekey(c, suffix)
		}
		nd.Children = kids
	}
	return nd
}

// groupNode builds the virtual group node: the value's label (its option
// label when the field declares one; for no value "none", or "other" when
// the level lists its values), the field as meta, a count badge, the
// query.group row token, and the facts queryGroup, groupField, groupKey and
// groupItemCount (the nodes directly in it).
func (s *shaper) groupNode(id string, level query.Key, key string, count int, kids []Node) Node {
	field := level.Field
	fd := s.defs[field]
	label := key
	if key == "" {
		label = level.GroupLabel()
	}
	for _, o := range fd.Options {
		if o.Value == key {
			label = o.Display()
			break
		}
	}
	name := fd.Display()
	if name == "" {
		name = field
	}
	return Node{
		ID:       id,
		Label:    label,
		Icon:     GroupIcon,
		IconTone: "muted",
		RowToken: GroupToken,
		Badges:   []ui.Badge{{Text: strconv.Itoa(count), Tone: "muted"}},
		Meta:     []ui.TreeMeta{{Text: name, Tone: "muted"}},
		Fields:   map[string]any{field: key},
		Facts: map[string]any{
			"queryGroup":     true,
			"groupField":     field,
			"groupKey":       key,
			"groupItemCount": count,
		},
		Children: kids,
	}
}

// flatWithPath lists, in drawing order, the nodes keep passes (every node
// when keep is nil) without their children, each with its ancestor labels
// as a muted "a › b" meta.
func flatWithPath(ns []Node, keep func(Node) bool, path []string, out []Node) []Node {
	for _, nd := range ns {
		kids := nd.Children
		if keep == nil || keep(nd) {
			nd.Children = nil
			if len(path) > 0 {
				nd.Meta = append(slices.Clone(nd.Meta), ui.TreeMeta{Text: strings.Join(path, " › "), Tone: "muted"})
			}
			out = append(out, nd)
		}
		out = flatWithPath(kids, keep, append(slices.Clone(path), nd.Label), out)
	}
	return out
}
