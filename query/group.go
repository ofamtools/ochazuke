package query

import (
	"slices"
	"strings"
)

// OtherGroupLabel is the label of a level's no-value group when the level
// lists its values: the group of items with none of them.
const OtherGroupLabel = "other"

// NoneGroupLabel is the label of a level's no-value group otherwise.
const NoneGroupLabel = "none"

// Group is one group of a grouped result: the field and the key (the
// value's text; "" for items with no value), the item indexes directly in
// it at the last level, and its nested groups at the levels above.
type Group struct {
	Field    string  `json:"field"`
	Key      string  `json:"key"`
	Count    int     `json:"count"`
	Items    []int   `json:"items,omitempty"`
	Children []Group `json:"children,omitempty"`
}

// Result is a query run over a FieldProvider: the matching items in order,
// the number of items it looked at, and the groups (nil when ungrouped).
type Result struct {
	Order  []int   `json:"order"`
	Total  int     `json:"total"`
	Groups []Group `json:"groups,omitempty"`
}

// GroupKeys returns, for each group level, the keys an item falls under:
// one per text of its value (a multi-valued field puts the item in several
// groups), or [""] when it has none.
func (c Compiled) GroupKeys(get Getter) [][]string {
	out := make([][]string, len(c.spec.Group))
	for i, g := range c.spec.Group {
		out[i] = g.GroupKeys(get(g.Field).Texts)
	}
	return out
}

// GroupKeys returns the group keys an item whose value has texts falls
// under at group level k: each distinct text, or with Values set each
// listed value it has (in the listed spelling, matched ignoring case); ""
// (the no-value group) when that leaves none.
func (k Key) GroupKeys(texts []string) []string {
	var out []string
	for _, t := range texts {
		key := t
		if len(k.Values) > 0 {
			i := k.ValueIndex(t)
			if i < 0 {
				continue
			}
			key = k.Values[i]
		}
		if !slices.Contains(out, key) {
			out = append(out, key)
		}
	}
	if len(out) == 0 {
		return []string{""}
	}
	return out
}

// ValueIndex is the position of text in k's listed values (ignoring case),
// or -1.
func (k Key) ValueIndex(text string) int {
	return slices.IndexFunc(k.Values, func(v string) bool { return strings.EqualFold(v, text) })
}

// GroupLabel is the label of the no-value group at level k: "other" when
// the level lists its values, "none" otherwise.
func (k Key) GroupLabel() string {
	if len(k.Values) > 0 {
		return OtherGroupLabel
	}
	return NoneGroupLabel
}

// CompareGroups orders two group keys at level k: listed values in their
// listed order and the no-value group "" last when Values is set, else by
// key ("" last) when the level sets a direction, else equal (first-seen
// order).
func (k Key) CompareGroups(a, b string) int {
	switch {
	case a == b, len(k.Values) == 0 && k.Dir == "":
		return 0
	case a == "":
		return 1
	case b == "":
		return -1
	case len(k.Values) > 0:
		return k.ValueIndex(a) - k.ValueIndex(b)
	case k.Dir != "":
		return compareKey(Text(a), Text(b), k.Desc())
	}
	return 0
}

// Run filters, sorts and groups p's items.
func (c Compiled) Run(p FieldProvider) Result {
	res := Result{Order: c.Order(p), Total: p.QueryLen()}
	if len(c.spec.Group) > 0 {
		res.Groups = c.groupLevel(p, res.Order, 0)
	}
	return res
}

// groupLevel splits items by the group key at level, in the order their
// first item arrives, by key when the level sets a direction, or in the
// listed order when it lists values (Key.CompareGroups), and recurses into
// the next level.
func (c Compiled) groupLevel(p FieldProvider, items []int, level int) []Group {
	lk := c.spec.Group[level]
	field := lk.Field
	var groups []Group
	at := map[string]int{}
	for _, i := range items {
		for _, key := range lk.GroupKeys(p.QueryItem(i)(field).Texts) {
			g, ok := at[key]
			if !ok {
				g = len(groups)
				at[key] = g
				groups = append(groups, Group{Field: field, Key: key})
			}
			groups[g].Items = append(groups[g].Items, i)
		}
	}
	slices.SortStableFunc(groups, func(a, b Group) int { return lk.CompareGroups(a.Key, b.Key) })
	for g := range groups {
		groups[g].Count = len(groups[g].Items)
		if level+1 < len(c.spec.Group) {
			groups[g].Children = c.groupLevel(p, groups[g].Items, level+1)
			groups[g].Items = nil
		}
	}
	return groups
}
