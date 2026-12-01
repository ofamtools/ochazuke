package query

import (
	"slices"
	"strings"
)

// Less reports whether item a orders before item b under the group keys
// that carry a direction (groups first) and then the sort keys. Empty
// values order last whatever the direction. Ties keep the given order when
// used with a stable sort.
func (c Compiled) Less(a, b Getter) bool { return c.compare(a, b) < 0 }

func (c Compiled) compare(a, b Getter) int {
	for _, k := range c.orderKeys() {
		if r := compareKey(a(k.Field), b(k.Field), k.Desc()); r != 0 {
			return r
		}
	}
	return 0
}

// orderKeys is the ordering, outermost first: group keys that set a
// direction, then the sort keys.
func (c Compiled) orderKeys() []Key {
	var keys []Key
	for _, g := range c.spec.Group {
		if g.Dir != "" {
			keys = append(keys, g)
		}
	}
	return append(keys, c.spec.Sort...)
}

// SortKeys is the spec's ordering, outermost first: group keys with a
// direction, then the sort keys.
func (q Spec) SortKeys() []Key { return Compiled{spec: q}.orderKeys() }

// Order returns the indexes of p's items that match, stably sorted.
func (c Compiled) Order(p FieldProvider) []int {
	idx := c.Filter(p)
	if len(c.orderKeys()) == 0 {
		return idx
	}
	slices.SortStableFunc(idx, func(i, j int) int { return c.compare(p.QueryItem(i), p.QueryItem(j)) })
	return idx
}

func compareKey(a, b Value, desc bool) int {
	switch {
	case a.IsEmpty() && b.IsEmpty():
		return 0
	case a.IsEmpty():
		return 1
	case b.IsEmpty():
		return -1
	}
	r := compareTyped(a, b)
	if desc {
		r = -r
	}
	return r
}

func compareTyped(a, b Value) int {
	switch {
	case a.HasNum && b.HasNum:
		return cmpFloat(a.Num, b.Num)
	case !a.Time.IsZero() && !b.Time.IsZero():
		return a.Time.Compare(b.Time)
	}
	return naturalCompare(strings.ToLower(a.First()), strings.ToLower(b.First()))
}

// naturalCompare orders text with digit runs compared by number, so "P2"
// comes before "P10".
func naturalCompare(a, b string) int {
	for a != "" && b != "" {
		da, ra := leadingDigits(a)
		db, rb := leadingDigits(b)
		if da != "" && db != "" {
			if r := compareDigits(da, db); r != 0 {
				return r
			}
			a, b = ra, rb
			continue
		}
		if a[0] != b[0] {
			return strings.Compare(a[:1], b[:1])
		}
		a, b = a[1:], b[1:]
	}
	return len(a) - len(b)
}

func leadingDigits(s string) (digits, rest string) {
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	return s[:i], s[i:]
}

func compareDigits(a, b string) int {
	a, b = strings.TrimLeft(a, "0"), strings.TrimLeft(b, "0")
	if len(a) != len(b) {
		return len(a) - len(b)
	}
	return strings.Compare(a, b)
}
