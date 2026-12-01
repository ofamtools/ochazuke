package query

import "slices"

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
		out[i] = groupTexts(get(g.Field))
	}
	return out
}

func groupTexts(v Value) []string {
	if v.IsEmpty() {
		return []string{""}
	}
	return slices.Clone(v.Texts)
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
// first item arrives, or by key when the level sets a direction, and
// recurses into the next level.
func (c Compiled) groupLevel(p FieldProvider, items []int, level int) []Group {
	field := c.spec.Group[level].Field
	var groups []Group
	at := map[string]int{}
	for _, i := range items {
		for _, key := range groupTexts(p.QueryItem(i)(field)) {
			g, ok := at[key]
			if !ok {
				g = len(groups)
				at[key] = g
				groups = append(groups, Group{Field: field, Key: key})
			}
			groups[g].Items = append(groups[g].Items, i)
		}
	}
	if key := c.spec.Group[level]; key.Dir != "" {
		slices.SortStableFunc(groups, func(a, b Group) int { return compareKey(Text(a.Key), Text(b.Key), key.Desc()) })
	}
	for g := range groups {
		groups[g].Count = len(groups[g].Items)
		if level+1 < len(c.spec.Group) {
			groups[g].Children = c.groupLevel(p, groups[g].Items, level+1)
			groups[g].Items = nil
		}
	}
	return groups
}
